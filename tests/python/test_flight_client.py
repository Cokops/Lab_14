import pytest
from unittest.mock import Mock, patch
import pyarrow.flight as flight
import pyarrow as pa

# Подменяем подключение к реальному серверу
@pytest.fixture
def mock_flight_client():
    client = Mock(spec=flight.FlightClient)
    return client

def test_connect_to_flight_server():
    with patch('pyarrow.flight.FlightClient') as mock:
        from python.flight_client import connect_to_flight_server
        mock_instance = mock.return_value
        mock_instance.list_flights.return_value = []

        client = connect_to_flight_server("localhost", 8080)
        assert client is not None
        mock.assert_called_once_with("grpc://localhost:8080")

def test_get_aggregated_data(mock_flight_client):
    with patch('python.flight_client.connect_to_flight_server', return_value=mock_flight_client):
        from python.flight_client import get_aggregated_data

        # Создаём фейковые данные
        schema = pa.schema([
            ('window_start', pa.timestamp('us')),
            ('window_end', pa.timestamp('us')),
            ('record_count', pa.int64()),
            ('avg_response_time', pa.float64()),
        ])
        batch = pa.RecordBatch.from_arrays([
            pa.array([1678888888000000], type=pa.timestamp('us')),
            pa.array([1678888918000000], type=pa.timestamp('us')),
            pa.array([100], type=pa.int64()),
            pa.array([250.5], type=pa.float64()),
        ], schema=schema)

        reader = Mock()
        reader.__iter__.return_value = [Mock(data=batch)]
        mock_flight_client.do_get.return_value = reader
        mock_flight_client.list_flights.return_value = [Mock()]

        table, bytes_received, duration = get_aggregated_data(mock_flight_client)
        assert table is not None
        assert table.num_rows == 1
        assert "record_count" in table.column_names