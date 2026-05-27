import asyncio
import aiofiles
import re
import json
import logging
from datetime import datetime
from dataclasses import dataclass
from typing import List, Dict, Any, Optional
import time
import os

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


class AsyncLogCollector:
    def __init__(self, buffer_size: int = 100):
        self.buffer_size = buffer_size
        self.buffer: List[LogEntry] = []
        self.lock = asyncio.Lock()
        self.parsing_pattern = re.compile(
            r'(?P<ip>\S+) - - \[(?P<timestamp>[^\]]+)\] "(?P<method>\S+) (?P<url>\S+) HTTP/\d\.\d" '
            r'(?P<status>\d+) \d+ "(?P<referrer>[^"]*)" "(?P<user_agent>[^"]*)"'
        )
        self.response_time_pattern = re.compile(r'response_time=(\d+)')
    
    async def parse_log_line(self, line: str) -> Optional[LogEntry]:
        """Парсинг одной строки лога"""
        line = line.strip()
        if not line:
            return None
            
        match = self.parsing_pattern.search(line)
        if not match:
            logger.warning(f"Невозможно распарсить строку: {line}")
            return None
        
        # Имитация времени ответа (в реальности это было бы в логе)
        response_time_match = self.response_time_pattern.search(line)
        response_time = int(response_time_match.group(1)) if response_time_match else 50 + (hash(line) % 100)
        
        try:
            return LogEntry(
                ip=match.group('ip'),
                timestamp=match.group('timestamp'),
                method=match.group('method'),
                url=match.group('url'),
                status_code=int(match.group('status')),
                response_time=response_time,
                user_agent=match.group('user_agent')
            )
        except Exception as e:
            logger.error(f"Ошибка при создании LogEntry: {e}")
            return None
    
    async def add_to_buffer(self, entry: LogEntry):
        """Добавление записи в буфер с пакетной записью"""
        async with self.lock:
            self.buffer.append(entry)
            
            if len(self.buffer) >= self.buffer_size:
                await self.flush_buffer()
    
    async def flush_buffer(self):
        """Сброс буфера в файл"""
        if not self.buffer:
            return
            
        async with self.lock:
            entries_to_write = self.buffer.copy()
            self.buffer.clear()
        
        # Асинхронная запись в файл
        async with aiofiles.open('parsed_logs.jsonl', 'a') as f:
            for entry in entries_to_write:
                await f.write(json.dumps(entry.__dict__) + '\n')
        
        logger.debug(f"Сброшено {len(entries_to_write)} записей в файл")
    
    async def process_file_chunk(self, lines: List[str]):
        """Обработка чанка строк"""
        tasks = []
        for line in lines:
            task = asyncio.create_task(self.parse_and_add(line))
            tasks.append(task)
        
        # Ожидаем выполнения всех задач
        await asyncio.gather(*tasks, return_exceptions=True)
    
    async def parse_and_add(self, line: str):
        """Парсинг строки и добавление в буфер"""
        entry = await self.parse_log_line(line)
        if entry:
            await self.add_to_buffer(entry)
    
    async def process_file(self, filename: str, num_readers: int = 50):
        """Параллельная обработка файла с несколькими читателями"""
        logger.info(f"Начало обработки файла {filename} с {num_readers} параллельными читателями")
        
        # Получаем размер файла
        file_size = os.path.getsize(filename)
        chunk_size = file_size // num_readers
        
        # Создаем задачи для каждого читателя
        tasks = []
        for i in range(num_readers):
            start_pos = i * chunk_size
            task = asyncio.create_task(self._reader_task(filename, start_pos, chunk_size, i))
            tasks.append(task)
        
        # Добавляем задачу для последнего чанка (на случай остатка)
        if file_size % num_readers > 0:
            last_start = num_readers * chunk_size
            task = asyncio.create_task(self._reader_task(filename, last_start, file_size - last_start, num_readers))
            tasks.append(task)
        
        # Ожидаем завершения всех задач
        await asyncio.gather(*tasks)
        
        # Сбрасываем оставшийся буфер
        await self.flush_buffer()
        logger.info("Обработка файла завершена")
    
    async def _reader_task(self, filename: str, start_pos: int, chunk_size: int, reader_id: int):
        """Задача читателя для чтения части файла"""
        try:
            async with aiofiles.open(filename, 'r') as f:
                # Переходим к начальной позиции
                await f.seek(start_pos)
                
                # Читаем чанк
                data = await f.read(chunk_size)
                lines = data.split('\n')
                
                # Обрабатываем строки
                for line in lines:
                    if line.strip():
                        await self.parse_and_add(line)
                
            logger.debug(f"Читатель {reader_id} обработал позиции {start_pos}-{start_pos + chunk_size}")
        except Exception as e:
            logger.error(f"Ошибка в читателе {reader_id}: {e}")

def main():
    # Генерация тестовых логов, если файл не существует
    if not os.path.exists('logs_10k.txt'):
        logger.info("Файл с логами не найден, генерация тестовых данных...")
        from log_generator import LogGenerator
        generator = LogGenerator(num_logs=10000)
        generator.generate_logs()
        generator.save_to_file('logs_10k.txt')
    
    collector = AsyncLogCollector(buffer_size=100)
    
    # Замер времени выполнения
    start_time = time.time()
    
    # Запуск сборщика
    asyncio.run(collector.process_file('logs_10k.txt', num_readers=50))
    
    end_time = time.time()
    execution_time = end_time - start_time
    
    logger.info(f"Время выполнения: {execution_time:.2f} сек")
    logger.info(f"Пропускная способность: {10000/execution_time:.2f} строк/сек")

if __name__ == "__main__":
    main()