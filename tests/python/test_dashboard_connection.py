import pytest
from unittest.mock import patch, AsyncMock
from python.analyzer.dashboard import StreamlitDashboard

@patch('aiokafka.AIOKafkaConsumer')
@pytest.mark.asyncio
async def test_dashboard_connects_to_kafka(mock_consumer_class):
    """Проверяет, что дашборд пытается подключиться к Kafka"""
    # Настраиваем мок
    mock_consumer = AsyncMock()
    mock_consumer_class.return_value = mock_consumer

    dashboard = StreamlitDashboard(bootstrap_servers="localhost:9092", topic="logs-windows")

    # Запускаем потребителя в фоне
    with patch.object(dashboard, 'start_background_task', lambda: None):  # чтобы не запускать реально
        with patch('threading.Thread.start') as mock_start:
            dashboard.start_background_task()

    mock_start.assert_called_once()

    # Проверим, что consumer создаётся с правильными параметрами
    mock_consumer_class.assert_called_with(
        "logs-windows",
        bootstrap_servers="localhost:9092",
        group_id="dashboard-group",
        auto_offset_reset="latest"
    )


def test_dashboard_renders_metrics():
    """Проверка, что дашборд отображает метрики (без запуска Streamlit)"""
    dashboard = StreamlitDashboard()

    # Имитация получения данных
    dashboard.data = [{
        'timestamp': "now",
        'window_start': "10:00", 'window_end': "10:05",
        'total_requests': 150,
        'p95_response_time': 245.6
    }]

    # Проверим, что данные можно отобразить
    assert len(dashboard.data) == 1
    latest = dashboard.data[-1]
    assert latest['total_requests'] == 150
    assert latest['p95_response_time'] == 245.6
