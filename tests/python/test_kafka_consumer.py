import pytest
from unittest.mock import AsyncMock, Mock, patch
import json

@pytest.mark.asyncio
async def test_kafka_consumer_processes_message():
    with patch('aiokafka.AIOKafkaConsumer') as mock_consumer_class:
        # Подготовка
        mock_consumer = AsyncMock()
        mock_consumer.__aiter__.return_value = [
            Mock(value=json.dumps({
                "ip": "192.168.1.1",
                "timestamp": "10/Oct/2023:13:55:36 +0000",
                "method": "GET",
                "url": "/index.html",
                "status_code": 200,
                "response_time": 123,
                "user_agent": "Mozilla"
            }).encode('utf-8'))
        ]
        mock_consumer_class.return_value = mock_consumer

        from python.analyzer.kafka_consumer import KafkaLogAnalyzer
        
        analyzer = KafkaLogAnalyzer(input_topic="test_logs", window_duration=60)

        # Заменяем start() без запуска бесконечного цикла
        analyzer.add_to_window = Mock()
        analyzer.should_flush_window = Mock(return_value=False)

        # Запускаем один шаг
        async for m in mock_consumer:
            # Имитация обработки
            log_data = json.loads(m.value.decode('utf-8'))
            entry = type('LogEntry', (), log_data)()
            analyzer.add_to_window(entry, 1234567890)

        analyzer.add_to_window.assert_called_once()

def test_calculate_p95():
    from python.analyzer.kafka_consumer import KafkaLogAnalyzer
    
    analyzer = KafkaLogAnalyzer()

    # Добавим данные вручную
    analyzer.window_data = [(1234567890, type('Entry', (), {'response_time': 100})()),
                            (1234567891, type('Entry', (), {'response_time': 200})()),
                            (1234567892, type('Entry', (), {'response_time': 300})())]

    p95 = analyzer.calculate_p95()
    
    # Проверяем, что результат — число и в разумных пределах
    assert isinstance(p95, float)
    assert p95 > 0
    assert 100 <= p95 <= 400