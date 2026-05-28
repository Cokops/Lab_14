import asyncio
import json
import logging
from dataclasses import dataclass
from typing import Dict, List, Optional
import time
from collections import defaultdict, deque
import statistics

from aiokafka import AIOKafkaConsumer, AIOKafkaProducer
import pyarrow as pa
import pyarrow.parquet as pq

# Настройка логирования
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

@dataclass
class LogEntry:
    ip: str
    timestamp: str
    method: str
    url: str
    status_code: int
    response_time: int
    user_agent: str

@dataclass
class WindowAggregation:
    window_start: str
    window_end: str
    url_counts: Dict[str, int]
    p95_response_time: float
    total_requests: int


class KafkaLogAnalyzer:
    def __init__(self, 
                 bootstrap_servers: str = "localhost:9092",
                 input_topic: str = "logs-aggregated",
                 output_topic: str = "logs-windows",
                 window_duration: int = 300):  # 5 минут
        self.bootstrap_servers = bootstrap_servers
        self.input_topic = input_topic
        self.output_topic = output_topic
        self.window_duration = window_duration  # в секундах
        
        # Окно данных
        self.window_data = deque()
        self.url_counts = defaultdict(int)
        
        # PyArrow schema для Parquet
        self.schema = pa.schema([
            pa.field("window_start", pa.timestamp('s')),
            pa.field("window_end", pa.timestamp('s')),
            pa.field("url", pa.string()),
            pa.field("count", pa.int64()),
            pa.field("p95_response_time", pa.float64())
        ])
        
        self.parquet_writer = None
        self.init_parquet_writer()
    
    def init_parquet_writer(self):
        """Инициализация Parquet-писателя"""
        try:
            self.parquet_writer = pq.ParquetWriter('windowed_aggregates.parquet', self.schema)
            logger.info("Parquet writer инициализирован")
        except Exception as e:
            logger.error(f"Ошибка инициализации Parquet writer: {e}")
    
    async def start(self):
        """Запуск консьюмера"""
        # Создаем consumer и producer
        consumer = AIOKafkaConsumer(
            self.input_topic,
            bootstrap_servers=self.bootstrap_servers,
            group_id="log-analyzer-group",
            auto_offset_reset="earliest"
        )
        
        producer = AIOKafkaProducer(bootstrap_servers=self.bootstrap_servers)
        
        await consumer.start()
        await producer.start()
        
        logger.info(f"Консьюмер запущен, слушает топик {self.input_topic}")
        
        try:
            async for msg in consumer:
                try:
                    # Десериализация сообщения
                    log_data = json.loads(msg.value.decode('utf-8'))
                    entry = LogEntry(**log_data)
                    
                    # Преобразуем timestamp в секунды
                    try:
                        ts = time.mktime(time.strptime(entry.timestamp, "%d/%b/%Y:%H:%M:%S %z"))
                    except ValueError:
                        ts = time.time()  # fallback
                    
                    # Добавляем в окно
                    self.add_to_window(entry, ts)
                    
                    # Проверяем, нужно ли сбросить окно
                    if self.should_flush_window():
                        await self.flush_window(producer)
                        
                except Exception as e:
                    logger.error(f"Ошибка обработки сообщения: {e}")
                    
        finally:
            await consumer.stop()
            await producer.stop()
            if self.parquet_writer:
                self.parquet_writer.close()
    
    def add_to_window(self, entry: LogEntry, timestamp: float):
        """Добавление записи в окно"""
        self.window_data.append((timestamp, entry))
        self.url_counts[entry.url] += 1
        
        # Удаляем старые записи
        cutoff = time.time() - self.window_duration
        while self.window_data and self.window_data[0][0] < cutoff:
            old_ts, old_entry = self.window_data.popleft()
            self.url_counts[old_entry.url] -= 1
            if self.url_counts[old_entry.url] <= 0:
                del self.url_counts[old_entry.url]
    
    def should_flush_window(self) -> bool:
        """Проверка, нужно ли сбросить окно"""
        if not self.window_data:
            return False
        
        # Сбрасываем каждые 30 секунд для актуальности
        last_timestamp = self.window_data[-1][0]
        return time.time() - last_timestamp > 30
    
    def calculate_p95(self) -> float:
        """Расчет p95 времени ответа"""
        if not self.window_data:
            return 0.0
        
        response_times = [entry[1].response_time for entry in self.window_data]
        return float(statistics.quantiles(response_times, n=100)[95])  # ← исправлено на [95]
    
    async def flush_window(self, producer: AIOKafkaProducer):
        """Сброс окна и отправка результатов"""
        if not self.window_data:
            return
        
        # Рассчитываем агрегаты
        window_start = min(ts for ts, _ in self.window_data)
        window_end = max(ts for ts, _ in self.window_data)
        p95 = self.calculate_p95()
        
        # Создаем записи для Parquet
        records = []
        for url, count in self.url_counts.items():
            record = {
                "window_start": int(window_start),
                "window_end": int(window_end),
                "url": url,
                "count": count,
                "p95_response_time": p95
            }
            records.append(record)
        
        # Запись в Parquet
        try:
            table = pa.Table.from_pylist(records, schema=self.schema)
            self.parquet_writer.write_table(table)
            logger.info(f"Записано {len(records)} оконных агрегатов в Parquet")
        except Exception as e:
            logger.error(f"Ошибка записи в Parquet: {e}")
        
        # Отправка в Kafka
        try:
            result = WindowAggregation(
                window_start=time.strftime("%Y-%m-%d %H:%M:%S", time.localtime(window_start)),
                window_end=time.strftime("%Y-%m-%d %H:%M:%S", time.localtime(window_end)),
                url_counts=dict(self.url_counts),
                p95_response_time=p95,
                total_requests=len(self.window_data)
            )
            
            await producer.send_and_wait(
                self.output_topic,
                json.dumps(result.__dict__).encode('utf-8')
            )
            
            logger.info(f"Оконные агрегаты отправлены: {len(self.url_counts)} URL, p95={p95:.2f}ms")
            
        except Exception as e:
            logger.error(f"Ошибка отправки в Kafka: {e}")
        
        # Очищаем окно
        self.window_data.clear()
        self.url_counts.clear()

def main():
    analyzer = KafkaLogAnalyzer()
    asyncio.run(analyzer.start())

if __name__ == "__main__":
    main()