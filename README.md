# Распределённый ETL конвейер анализа логов Nginx

## Архитектура

1. **Сборщик логов (Go)**: читает логи с диска, отправляет в Kafka.
2. **Агрегатор (Python/Polars)**: читает из Kafka, агрегирует по окнам, передаёт в Arrow.
3. **Хранилище (DuckDB)**: хранит агрегированные данные.
4. **Веб-интерфейс (Streamlit)**: визуализация дашборда.
5. **Оркестрация (Docker/Kubernetes)**: деплой и масштабирование.

## Технологии

- Go: high-performance log shipper
- Polars: vectorized window aggregation
- Apache Arrow: zero-copy data transfer
- DuckDB: analytical database
- Streamlit: interactive dashboard
- Kafka: pub/sub messaging
- Docker/Kubernetes: container orchestration

## Запуск

```bash
# Установка зависимостей
pip install polars duckdb streamlit pyarrow kafka-python

# Запуск инфраструктуры
docker-compose up -d

# Запуск компонентов
go run collector/main.go &
python aggregator.py &
streamlit run dashboard.py
```
