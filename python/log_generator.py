import asyncio
import aiohttp
import random
import string
from datetime import datetime, timedelta
import logging
import json
from typing import List, Dict, Any
import time

# Настройка логирования
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

# Шаблон лога Nginx
LOG_FORMAT = '{ip} - - [{timestamp}] "{method} {url} HTTP/1.1" {status} {size} "{referrer}" "{user_agent}"'

# Список возможных значений
IP_POOL = [f"192.168.1.{i}" for i in range(1, 50)] + [f"10.0.0.{i}" for i in range(1, 50)]
METHODS = ['GET', 'POST', 'PUT', 'DELETE']
URLS = ['/api/users', '/api/products', '/api/orders', '/static/css/app.css', '/static/js/main.js', '/health']
STATUSES = [200, 201, 400, 401, 403, 404, 500, 502, 503]
SIZES = [256, 512, 1024, 2048, 4096, 8192]
REFERRERS = ['-', 'https://google.com', 'https://bing.com', 'https://yandex.ru']
USER_AGENTS = [
    'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
    'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36',
    'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36',
    'curl/7.68.0',
    'python-requests/2.25.1'
]


class LogGenerator:
    def __init__(self, num_logs: int = 10000):
        self.num_logs = num_logs
        self.logs: List[str] = []
    
    def generate_timestamp(self) -> str:
        now = datetime.now() - timedelta(minutes=random.randint(0, 1440))  # Последние 24 часа
        return now.strftime('%d/%b/%Y:%H:%M:%S %z')
    
    def generate_log_line(self) -> str:
        log = LOG_FORMAT.format(
            ip=random.choice(IP_POOL),
            timestamp=self.generate_timestamp(),
            method=random.choice(METHODS),
            url=random.choice(URLS),
            status=random.choice(STATUSES),
            size=random.choice(SIZES),
            referrer=random.choice(REFERRERS),
            user_agent=random.choice(USER_AGENTS)
        )
        return log
    
    def generate_logs(self) -> List[str]:
        """Синхронная генерация логов"""
        logger.info(f"Генерация {self.num_logs} лог-строк...")
        self.logs = [self.generate_log_line() for _ in range(self.num_logs)]
        logger.info("Генерация логов завершена")
        return self.logs
    
    async def generate_logs_async(self) -> List[str]:
        """Асинхронная генерация логов"""
        logger.info(f"Асинхронная генерация {self.num_logs} лог-строк...")
        
        # Разбиваем на чанки для лучшей производительности
        chunk_size = 1000
        chunks = [self.num_logs // chunk_size] * chunk_size
        
        tasks = []
        for _ in range(chunk_size):
            task = asyncio.create_task(self._generate_chunk(min(chunk_size, self.num_logs)))
            tasks.append(task)
        
        results = await asyncio.gather(*tasks)
        self.logs = [log for chunk in results for log in chunk]
        
        logger.info("Асинхронная генерация логов завершена")
        return self.logs
    
    async def _generate_chunk(self, size: int) -> List[str]:
        """Генерация чанка логов"""
        return [self.generate_log_line() for _ in range(size)]
    
    def save_to_file(self, filename: str = "logs.txt"):
        """Сохранение логов в файл"""
        with open(filename, 'w') as f:
            f.writelines(self.logs)
        logger.info(f"Логи сохранены в {filename}")
    
    def get_logs(self) -> List[str]:
        return self.logs

def main():
    generator = LogGenerator(num_logs=10000)
    logs = generator.generate_logs()
    generator.save_to_file("logs_10k.txt")
    
    # Сохраняем небольшой образец для тестирования
    with open("logs_sample.txt", "w") as f:
        f.writelines(logs[:100])
    
    logger.info("Пример логов сгенерирован")

if __name__ == "__main__":
    main()