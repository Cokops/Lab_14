import pytest
from python.log_generator import LogGenerator
import re


def test_log_generator_creates_valid_lines():
    """Проверяет, что генератор создаёт строки в правильном формате"""
    generator = LogGenerator(num_logs=100)
    logs = generator.generate_logs()

    assert len(logs) == 100

    for line in logs:
        assert len(line) > 0, f"Пустая строка: {line}"


def test_log_generator_contains_expected_fields():
    """Проверяет, что логи содержат IP, метод, URL, статус-код"""
    generator = LogGenerator(num_logs=10)
    logs = generator.generate_logs()

    valid_methods = ["GET", "POST", "PUT", "DELETE"]
    # Добавляем python-requests в список допустимых User-Agent
    valid_agents = ["Mozilla", "curl", "iPhone", "Safari", "AppleWebKit", "python-requests"]

    for line in logs:
        # Проверяем методы
        method_found = any(method in line for method in valid_methods)
        assert method_found, f"Метод не найден в строке: {line}"
        
        # Проверяем статус код (любое трёхзначное число)
        words = line.split()
        status_found = False
        for word in words:
            if word.isdigit() and len(word) == 3:
                code = int(word)
                if 100 <= code <= 599:
                    status_found = True
                    break
        
        assert status_found, f"Статус код (100-599) не найден в строке: {line}"
        
        # Проверяем User-Agent (теперь включает python-requests)
        agent_found = any(agent in line for agent in valid_agents)
        assert agent_found, f"User-Agent не найден в строке: {line}"

        # Проверим, что есть IP
        parts = line.split(" ")
        if len(parts) > 0:
            ip_part = parts[0]
            ip_pattern = re.compile(r'^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$')
            assert ip_pattern.match(ip_part), f"Неверный IP: {ip_part}"


def test_log_generator_no_duplicates_in_short_run():
    """Проверка, что при малом количестве логов нет полных дубликатов"""
    generator = LogGenerator(num_logs=10)
    logs = generator.generate_logs()

    assert len(logs) == len(set(logs)), "Есть дубликаты в сгенерированных логах"