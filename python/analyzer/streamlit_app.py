import streamlit as st
import pandas as pd
import plotly.express as px
import plotly.graph_objects as go
import asyncio
import threading
import json
import time
from datetime import datetime, timedelta
from aiokafka import AIOKafkaConsumer
import logging
import os

# Настройка логирования
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


class LogDashboard:
    def __init__(self, bootstrap_servers: str = "localhost:9092", 
                 topic: str = "logs-aggregated", 
                 parquet_path: str = "windowed_aggregates.parquet"):
        self.bootstrap_servers = bootstrap_servers
        self.topic = topic
        self.parquet_path = parquet_path
        self.data = []
        self.lock = threading.Lock()
        self.use_kafka = True
        self.consumer_task = None
        
        # Настройка Streamlit
        st.set_page_config(page_title="Nginx/Apache Log Dashboard", layout="wide")
        
    async def kafka_consumer(self):
        """Асинхронный консьюмер для получения сырых логов из Kafka"""
        consumer = AIOKafkaConsumer(
            self.topic,
            bootstrap_servers=self.bootstrap_servers,
            group_id="dashboard-group-v2",
            auto_offset_reset="latest"
        )
        
        await consumer.start()
        logger.info(f"Dashboard consumer запущен, слушает {self.topic}")
        
        try:
            async for msg in consumer:
                try:
                    log_data = json.loads(msg.value.decode('utf-8'))
                    
                    # Добавляем в данные под блокировкой
                    with self.lock:
                        self.data.append({
                            'timestamp': datetime.now(),
                            'ip': log_data.get('ip', 'N/A'),
                            'method': log_data.get('method', 'N/A'),
                            'url': log_data.get('url', 'N/A'),
                            'status_code': log_data.get('status_code', 0),
                            'response_time': log_data.get('response_time', 0),
                            'user_agent': log_data.get('user_agent', 'N/A')
                        })
                        
                        # Ограничиваем размер истории (последние 1000 записей)
                        if len(self.data) > 1000:
                            self.data = self.data[-1000:]
                            
                    logger.info(f"Получен новый лог: {log_data.get('url', 'N/A')} [{log_data.get('status_code', 0)}]")
                    
                except Exception as e:
                    logger.error(f"Ошибка обработки сообщения: {e}")
                    
        finally:
            await consumer.stop()
    
    def load_from_parquet(self):
        """Загрузка данных из Parquet-файла"""
        try:
            if os.path.exists(self.parquet_path):
                table = pd.read_parquet(self.parquet_path)
                df = table.to_pandas()
                
                # Преобразуем timestamp в datetime
                for col in ['window_start', 'window_end']:
                    if col in df.columns:
                        df[col] = pd.to_datetime(df[col], unit='s')
                
                with self.lock:
                    # Конвертируем DataFrame в список словарей для совместимости
                    self.data = df.to_dict('records')
                    
                logger.info(f"Загружено {len(df)} записей из {self.parquet_path}")
            else:
                logger.warning(f"Файл {self.parquet_path} не найден")
                
        except Exception as e:
            logger.error(f"Ошибка загрузки Parquet: {e}")
    
    def start_background_consumer(self):
        """Запуск асинхронного консьюмера в фоновом потоке"""
        def run_consumer():
            asyncio.run(self.kafka_consumer())
        
        thread = threading.Thread(target=run_consumer, daemon=True)
        thread.start()
    
    def get_data_df(self):
        """Получение данных в виде DataFrame"""
        with self.lock:
            if not self.data:
                return pd.DataFrame()
            return pd.DataFrame(self.data)
    
    def render(self):
        """Отрисовка дашборда"""
        st.title("📊 Nginx/Apache Log Analytics Dashboard")
        st.write("_Автоматически обновляется каждые 5 секунд_")
        
        # Переключатель источника данных
        col1, col2 = st.columns(2)
        with col1:
            self.use_kafka = st.radio("Источник данных:", ["Kafka", "Parquet-файл"]) == "Kafka"
        
        with col2:
            if st.button("Обновить данные"):
                if not self.use_kafka:
                    self.load_from_parquet()
        
        df = self.get_data_df()
        
        if df.empty:
            st.info("Нет данных для отображения. Проверьте подключение к Kafka или наличие Parquet-файла.")
            return
        
        # Преобразуем timestamp, если есть
        if 'timestamp' in df.columns:
            df['timestamp'] = pd.to_datetime(df['timestamp'])
        
        # Фильтрация данных за последние 5 минут
        now = datetime.now()
        five_minutes_ago = now - timedelta(minutes=5)
        
        if 'timestamp' in df.columns:
            recent_df = df[df['timestamp'] >= five_minutes_ago]
        else:
            recent_df = df
        
        # Метрики
        st.header("📌 Основные метрики")
        col1, col2, col3, col4 = st.columns(4)
        
        total_requests = len(recent_df)
        status_200 = len(recent_df[recent_df['status_code'] == 200])
        status_404 = len(recent_df[recent_df['status_code'] == 404])
        status_500 = len(recent_df[recent_df['status_code'] == 500])

        with col1:
            st.metric("Всего запросов", total_requests)
        with col2:
            st.metric("Успешные (200)", status_200)
        with col3:
            st.metric("Ошибки (404)", status_404)
        with col4:
            st.metric("Серверные ошибки (500)", status_500)

        # График: количество запросов по статусам
        st.header("📈 Количество запросов по статусам (последние 5 минут)")
        
        status_counts = recent_df['status_code'].value_counts().reset_index()
        status_counts.columns = ['status_code', 'count']
        
        fig1 = px.bar(status_counts, 
                     x='status_code', 
                     y='count',
                     color='status_code',
                     title='Распределение статусов HTTP',
                     labels={'count': 'Количество', 'status_code': 'Код статуса'},
                     text='count')
        fig1.update_layout(showlegend=False)
        st.plotly_chart(fig1, use_container_width=True)

        # Гистограмма времени ответа
        st.header("⏱ Гистограмма времени ответа")
        
        if 'response_time' in df.columns and not df['response_time'].empty:
            fig2 = px.histogram(df, 
                               x='response_time',
                               nbins=50,
                               title='Распределение времени ответа',
                               labels={'response_time': 'Время ответа (мс)', 'count': 'Количество'})
            st.plotly_chart(fig2, use_container_width=True)
            
            # Статистика по времени ответа
            col1, col2, col3 = st.columns(3)
            with col1:
                st.metric("Среднее время", f"{df['response_time'].mean():.2f} мс")
            with col2:
                st.metric("Медиана", f"{df['response_time'].median():.2f} мс")
            with col3:
                st.metric("p95", f"{df['response_time'].quantile(0.95):.2f} мс")
        else:
            st.warning("Нет данных о времени ответа.")

        # Таблица топ-10 URL по частоте
        st.header("🏆 Топ-10 URL по частоте запросов")
        
        if 'url' in df.columns:
            url_counts = df['url'].value_counts().head(10).reset_index()
            url_counts.columns = ['URL', 'Количество запросов']
            
            fig3 = go.Figure(data=[go.Table(
                header=dict(values=list(url_counts.columns),
                            fill_color='paleturquoise',
                            align='left'),
                cells=dict(values=[url_counts['URL'], url_counts['Количество запросов']],
                          fill_color='lavender',
                          align='left'))
            ])
            fig3.update_layout(title="Топ-10 наиболее запрашиваемых URL")
            st.plotly_chart(fig3, use_container_width=True)
        else:
            st.warning("Нет данных об URL.")

        # Детали последних запросов
        st.header("📋 Последние 10 запросов")
        display_cols = ['timestamp', 'ip', 'method', 'url', 'status_code', 'response_time']
        available_cols = [col for col in display_cols if col in df.columns]
        
        if 'timestamp' in df.columns:
            latest_df = df.sort_values('timestamp', ascending=False)[available_cols].head(10)
        else:
            latest_df = df[available_cols].head(10)
            
        st.dataframe(latest_df, use_container_width=True)

        # Статус подключения
        st.sidebar.header("🔧 Настройки подключения")
        bootstrap_input = st.sidebar.text_input("Kafka Bootstrap Servers", self.bootstrap_servers)
        topic_input = st.sidebar.text_input("Kafka Topic", self.topic)
        parquet_input = st.sidebar.text_input("Parquet File Path", self.parquet_path)
        
        if bootstrap_input != self.bootstrap_servers or topic_input != self.topic:
            self.bootstrap_servers = bootstrap_input
            self.topic = topic_input
            st.experimental_rerun()  # Перезапуск при изменении настроек

        st.sidebar.write(f"Используется: {"Kafka" if self.use_kafka else "Parquet-файл"}")
        st.sidebar.write(f"Количество записей: {len(df)}")
        st.sidebar.success("Дашборд активен")
    
    def run(self):
        """Запуск дашборда"""
        # Запускаем фоновый консьюмер, если используем Kafka
        if self.use_kafka and self.consumer_task is None:
            self.start_background_consumer()
            self.consumer_task = True
        
        # Загружаем из Parquet, если не используем Kafka
        if not self.use_kafka:
            self.load_from_parquet()

        # Основной цикл обновления
        while True:
            self.render()
            time.sleep(5)

# Запуск для Streamlit
def main():
    # Устанавливаем переменные окружения для Kafka, если нужно
    bootstrap_servers = os.getenv("KAFKA_BOOTSTRAP_SERVERS", "localhost:9092")
    topic = os.getenv("KAFKA_TOPIC", "logs-aggregated")
    parquet_path = os.getenv("PARQUET_PATH", "windowed_aggregates.parquet")
    
    dashboard = LogDashboard(
        bootstrap_servers=bootstrap_servers,
        topic=topic,
        parquet_path=parquet_path
    )
    
    dashboard.run()

if __name__ == "__main__":
    main()