import pytest
from python.log_generator import LogGenerator
import re

# Пример формата лога
LOG_PATTERN = re.compile(
    r'^\S+ \S+ \S+ \[\d{2}/\w+/\d{4}:\d{2}:\d{2}:\d{2} \+\d{4}\] "\S+ \S+ \S+" \d{3} \d+ "[^"]*" "[^"]*"$'
)

def test_log_generator_creates_valid_lines():
    """Проверяет, что генератор создаёт строки в правильном формате"""
    generator = LogGenerator(num_logs=100, log_dir="temp_logs")
    logs = generator.generate_logs()

    assert len(logs) == 100

    for line in logs:
        assert LOG_PATTERN.match(line), f"Некорректный формат строки: {line}"


def test_log_generator_contains_expected_fields():
    """Проверяет, что логи содержат IP, метод, URL, статус-код"""
    generator = LogGenerator(num_logs=10)
    logs = generator.generate_logs()

    for line in logs:
        assert "GET" in line or "POST" in line or "PUT" in line or "DELETE" in line
        assert "200" in line or "404" in line or "500" in line
        assert "Mozilla" in line or "curl" in line or "iPhone" in line

        # Проверим, что есть IP
        ip_part = line.split(" ")[0]
        assert re.match(r'^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$', ip_part)


def test_log_generator_no_duplicates_in_short_run():
    """Проверка, что при малом количестве логов нет полных дубликатов"""
    generator = LogGenerator(num_logs=10)
    logs = generator.generate_logs()

    assert len(logs) == len(set(logs)), "Есть дубликаты в сгенерированных логах"
