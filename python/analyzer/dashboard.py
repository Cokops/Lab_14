import streamlit as st
import json
import asyncio
import threading
from aiokafka import AIOKafkaConsumer
import plotly.express as px
import plotly.graph_objects as go
from datetime import datetime
import pandas as pd
import logging

# Настройка логирования
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


class StreamlitDashboard:
    def __init__(self, bootstrap_servers: str = "localhost:9092", topic: str = "logs-windows"):
        self.bootstrap_servers = bootstrap_servers
        self.topic = topic
        self.data = []
        self.lock = threading.Lock()
        
        # Настройка Streamlit
        st.set_page_config(page_title="Log Analyzer Dashboard", layout="wide")
        
    async def start_consumer(self):
        """Асинхронный консьюмер для получения данных из Kafka"""
        consumer = AIOKafkaConsumer(
            self.topic,
            bootstrap_servers=self.bootstrap_servers,
            group_id="dashboard-group",
            auto_offset_reset="latest"
        )
        
        await consumer.start()
        logger.info(f"Dashboard consumer запущен, слушает {self.topic}")
        
        try:
            async for msg in consumer:
                try:
                    data = json.loads(msg.value.decode('utf-8'))
                    
                    # Добавляем в данные под блокировкой
                    with self.lock:
                        self.data.append({
                            'timestamp': datetime.now(),
                            'window_start': data['window_start'],
                            'window_end': data['window_end'],
                            'total_requests': data['total_requests'],
                            'p95_response_time': data['p95_response_time']
                        })
                        
                        # Ограничиваем размер истории
                        if len(self.data) > 100:
                            self.data = self.data[-100:]
                            
                    logger.info(f"Получены новые агрегаты: {data['total_requests']} запросов, p95={data['p95_response_time']:.2f}ms")
                    
                except Exception as e:
                    logger.error(f"Ошибка обработки сообщения: {e}")
                    
        finally:
            await consumer.stop()
    
    def start_background_task(self):
        """Запуск асинхронного консьюмера в фоновом потоке"""
        def run_consumer():
            asyncio.run(self.start_consumer())
        
        thread = threading.Thread(target=run_consumer, daemon=True)
        thread.start()
    
    def render(self):
        """Отрисовка дашборда"""
        st.title("🚀 Log Analyzer Dashboard")
        
        # Верхняя панель метрик
        col1, col2, col3 = st.columns(3)
        
        with self.lock:
            if self.data:
                latest = self.data[-1]
                
                with col1:
                    st.metric("Окно", f"{latest['window_start']} - {latest['window_end']}")
                
                with col2:
                    st.metric("Запросов", latest['total_requests'])
                
                with col3:
                    st.metric("p95 Response Time", f"{latest['p95_response_time']:.2f} ms")
            else:
                with col1:
                    st.metric("Окно", "N/A")
                with col2:
                    st.metric("Запросов", "0")
                with col3:
                    st.metric("p95 Response Time", "0.00 ms")
        
        # Графики
        st.header("📈 Графики производительности")
        
        with self.lock:
            if len(self.data) > 1:
                df = pd.DataFrame(self.data)
                
                # График p95 response time
                fig1 = px.line(df, x='timestamp', y='p95_response_time', 
                             title='p95 Response Time over Time',
                             labels={'p95_response_time': 'p95 Response Time (ms)', 'timestamp': 'Time'})
                st.plotly_chart(fig1, use_container_width=True)
                
                # График количества запросов
                fig2 = px.bar(df, x='timestamp', y='total_requests',
                            title='Total Requests per Window',
                            labels={'total_requests': 'Total Requests', 'timestamp': 'Time'})
                st.plotly_chart(fig2, use_container_width=True)
            else:
                st.info("Ожидание данных из Kafka...")
        
        # Таблица последних событий
        st.header("📋 Последние оконные агрегаты")
        with self.lock:
            if self.data:
                df_display = pd.DataFrame(self.data)
                df_display = df_display[['timestamp', 'window_start', 'window_end', 'total_requests', 'p95_response_time']]
                df_display = df_display.tail(10)
                st.dataframe(df_display, use_container_width=True)
            else:
                st.write("Нет данных для отображения")
        
        # Статус
        st.sidebar.header("Системный статус")
        with self.lock:
            st.sidebar.write(f"Количество событий: {len(self.data)}")
        st.sidebar.write(f"Топик: {self.topic}")
        st.sidebar.write(f"Серверы: {self.bootstrap_servers}")
        st.sidebar.success("Соединение активно")
    
    def run(self):
        """Запуск дашборда"""
        # Запускаем фоновую задачу
        self.start_background_task()
        
        # Обновляем каждые 5 секунд
        while True:
            self.render()
            time.sleep(5)

# Запуск для Streamlit
def main():
    dashboard = StreamlitDashboard()
    dashboard.run()

if __name__ == "__main__":
    main()