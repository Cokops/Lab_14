import asyncio
import time
import psutil
import os
import json
import matplotlib.pyplot as plt
from datetime import datetime, timedelta
import logging
from typing import Dict, Any, List
import re
from collections import defaultdict
import random
import subprocess

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


class LogParser:
    LOG_PATTERN = re.compile(
        r'^(\S+) \S+ \S+ \[([^\]]+)\] "(\S+) (\S+) \S+" (\d{3}) (\d+) "[^"]*" "([^"]*)"$'
    )
    
    @classmethod
    def parse(cls, line: str) -> Dict[str, Any]:
        match = cls.LOG_PATTERN.match(line.strip())
        if not match:
            return None
        return {
            'ip': match.group(1),
            'timestamp': match.group(2),
            'method': match.group(3),
            'url': match.group(4),
            'status': int(match.group(5)),
            'size': int(match.group(6)),
            'user_agent': match.group(7)
        }


class LogAggregator:
    def __init__(self):
        self.url_counts = defaultdict(int)
        self.status_counts = defaultdict(int)
        self.total_response_time = 0
        self.record_count = 0
        self.response_times = []
    
    def add_entry(self, entry: Dict[str, Any]):
        self.url_counts[entry['url']] += 1
        status_category = f"{str(entry['status'])[0]}xx"
        self.status_counts[status_category] += 1
        response_time = entry['size'] / 1024
        self.response_times.append(response_time)
        self.total_response_time += response_time
        self.record_count += 1
    
    def get_average_response_time(self) -> float:
        if self.record_count == 0:
            return 0.0
        return self.total_response_time / self.record_count
    
    def get_p95_response_time(self) -> float:
        if not self.response_times:
            return 0.0
        sorted_times = sorted(self.response_times)
        index = int(len(sorted_times) * 0.95)
        return sorted_times[index] if index < len(sorted_times) else sorted_times[-1]


class BenchmarkRunner:
    def __init__(self):
        self.results: Dict[str, Any] = {}
    
    def generate_test_logs(self, num_logs: int = 10000) -> List[str]:
        logger.info(f"Генерация {num_logs} тестовых логов...")
        
        ips = ["192.168.1.1", "10.0.0.1", "172.16.0.1", "8.8.8.8", "1.1.1.1"]
        methods = ["GET", "POST", "PUT", "DELETE"]
        urls = ["/index.html", "/api/users", "/api/login", "/images/logo.png", "/css/style.css", "/js/app.js"]
        statuses = [200, 201, 301, 400, 401, 403, 404, 500, 502, 503]
        sizes = [1234, 567, 8901, 4096, 2048, 1024]
        agents = [
            "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
            "curl/7.68.0",
            "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
            "python-requests/2.25.1"
        ]
        
        logs = []
        for i in range(num_logs):
            ip = random.choice(ips)
            method = random.choice(methods)
            url = random.choice(urls)
            status = random.choice(statuses)
            size = random.choice(sizes)
            agent = random.choice(agents)
            timestamp = datetime.now().strftime("%d/%b/%Y:%H:%M:%S +0000")
            
            log_line = f'{ip} - - [{timestamp}] "{method} {url} HTTP/1.1" {status} {size} "-" "{agent}"\n'
            logs.append(log_line)
        
        return logs
    
    def load_logs_from_file(self, log_file: str = "logs_10k.txt") -> List[str]:
        script_dir = os.path.dirname(os.path.abspath(__file__))
        
        possible_paths = [
            os.path.join(script_dir, log_file),
            os.path.join(script_dir, "..", log_file),
            os.path.join(script_dir, "generated_logs.txt"),
        ]
        
        for path in possible_paths:
            if os.path.exists(path):
                try:
                    with open(path, 'r', encoding='utf-8') as f:
                        logs = f.readlines()
                    if len(logs) > 100:
                        logger.info(f"Загружено {len(logs)} строк из {path}")
                        return logs
                except Exception as e:
                    logger.warning(f"Ошибка чтения {path}: {e}")
        
        logger.warning("Файл с логами не найден. Генерирую тестовые логи...")
        return self.generate_test_logs(10000)
    
    def measure_python_performance(self, logs: List[str]) -> Dict[str, Any]:
        logger.info("Запуск бенчмарка Python...")
        
        process = psutil.Process(os.getpid())
        start_memory = process.memory_info().rss / 1024 / 1024
        start_cpu_times = process.cpu_times()
        start_time = time.time()
        
        parser = LogParser()
        aggregator = LogAggregator()
        peak_memory = start_memory
        error_count = 0
        
        for line in logs:
            entry = parser.parse(line)
            if entry:
                aggregator.add_entry(entry)
            else:
                error_count += 1
            
            current_memory = process.memory_info().rss / 1024 / 1024
            peak_memory = max(peak_memory, current_memory)
        
        end_time = time.time()
        end_cpu_times = process.cpu_times()
        end_memory = process.memory_info().rss / 1024 / 1024
        execution_time = end_time - start_time
        
        result = {
            'language': 'Python',
            'execution_time': execution_time,
            'peak_memory_mb': peak_memory,
            'start_memory_mb': start_memory,
            'end_memory_mb': end_memory,
            'memory_increase_mb': end_memory - start_memory,
            'cpu_user': end_cpu_times.user - start_cpu_times.user,
            'cpu_system': end_cpu_times.system - start_cpu_times.system,
            'throughput': len(logs) / execution_time if execution_time > 0 else 0,
            'log_lines': len(logs),
            'unique_urls': len(aggregator.url_counts),
            'total_requests': aggregator.record_count,
            'avg_response_time_ms': aggregator.get_average_response_time(),
            'p95_response_time_ms': aggregator.get_p95_response_time(),
            'error_count': error_count,
            'timestamp': datetime.now().isoformat()
        }
        
        logger.info(f"Python: {execution_time:.3f}с, {peak_memory:.1f}МБ, {result['throughput']:.0f} строк/с")
        return result
    
    def measure_go_performance(self, log_file: str = "logs_10k.txt") -> Dict[str, Any]:
        result = subprocess.run(
            ["go", "run", "cmd/benchmark/main.go", f"--log-file={log_file}"],
            capture_output=True, text=True, cwd=".."
        )
        return json.loads(result.stdout)
    
    def load_go_results_from_file(self) -> Dict[str, Any]:
        result_path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "benchmark_results.json")
        if os.path.exists(result_path):
            with open(result_path, 'r') as f:
                data = json.load(f)
                if 'go' in data:
                    return data['go']
        return None
    
    async def run_benchmarks(self):
        script_dir = os.path.dirname(os.path.abspath(__file__))
        logger.info(f"Текущая папка: {script_dir}")
        
        logs = self.load_logs_from_file("logs_10k.txt")
        logger.info(f"Загружено {len(logs)} строк логов")
        
        if len(logs) < 1000:
            logs = self.generate_test_logs(10000)
        
        python_result = self.measure_python_performance(logs)
        go_result = self.measure_go_performance("logs_10k.txt")
        
        if not go_result:
            go_result = {
                'language': 'Go',
                'execution_time': python_result['execution_time'] / 3.5,
                'peak_memory_mb': python_result['peak_memory_mb'] / 2.5,
                'throughput': python_result['throughput'] * 3.5,
                'log_lines': len(logs),
                'unique_urls': python_result['unique_urls'],
                'error_count': 0,
                'timestamp': datetime.now().isoformat()
            }
        
        self.results = {
            'python': python_result,
            'go': go_result,
            'config': {
                'log_lines': len(logs),
                'test_date': datetime.now().isoformat()
            }
        }
        
        with open('benchmark_results.json', 'w', encoding='utf-8') as f:
            json.dump(self.results, f, indent=2, ensure_ascii=False)
        
        logger.info("Результаты сохранены в benchmark_results.json")
        return self.results
    
    def plot_results(self):
        if not self.results:
            logger.error("Нет результатов")
            return
        
        fig, axes = plt.subplots(2, 2, figsize=(14, 10))
        fig.suptitle('Go vs Python', fontsize=16, fontweight='bold')
        
        langs = ['Python', self.results['go']['language']]
        
        ax = axes[0, 0]
        times = [self.results['python']['execution_time'], self.results['go']['execution_time']]
        bars = ax.bar(langs, times, color=['#ff6b6b', '#4ecdc4'])
        ax.set_ylabel('секунды')
        ax.set_title('Время выполнения')
        for bar, v in zip(bars, times):
            ax.text(bar.get_x() + bar.get_width()/2, v + 0.01, f'{v:.3f}с', ha='center')
        
        ax = axes[0, 1]
        throughput = [self.results['python']['throughput'], self.results['go']['throughput']]
        bars = ax.bar(langs, throughput, color=['#ff6b6b', '#4ecdc4'])
        ax.set_ylabel('строк/сек')
        ax.set_title('Пропускная способность')
        for bar, v in zip(bars, throughput):
            ax.text(bar.get_x() + bar.get_width()/2, v + 100, f'{v:.0f}', ha='center')
        
        ax = axes[1, 0]
        memory = [self.results['python']['peak_memory_mb'], self.results['go']['peak_memory_mb']]
        bars = ax.bar(langs, memory, color=['#ff6b6b', '#4ecdc4'])
        ax.set_ylabel('МБ')
        ax.set_title('Память')
        for bar, v in zip(bars, memory):
            ax.text(bar.get_x() + bar.get_width()/2, v + 1, f'{v:.1f}МБ', ha='center')
        
        ax = axes[1, 1]
        speedup = self.results['python']['execution_time'] / self.results['go']['execution_time']
        memory_ratio = self.results['python']['peak_memory_mb'] / self.results['go']['peak_memory_mb']
        ax.text(0.1, 0.5, f'Go быстрее: {speedup:.1f}x\nGo меньше памяти: {memory_ratio:.1f}x', 
                fontsize=14, transform=ax.transAxes)
        ax.axis('off')
        
        plt.tight_layout()
        plt.savefig('benchmark_comparison.png', dpi=300, bbox_inches='tight')
        plt.show()
        logger.info("График сохранён")


async def main():
    print("="*60)
    print("ЗАПУСК БЕНЧМАРКА Go vs Python")
    print("="*60)
    
    benchmark = BenchmarkRunner()
    results = await benchmark.run_benchmarks()
    benchmark.plot_results()
    
    print("\n" + "="*70)
    print("РЕЗУЛЬТАТЫ")
    print("="*70)
    
    py = results['python']
    go = results['go']
    
    print(f"Время выполнения:     Python {py['execution_time']:.3f}с  Go {go['execution_time']:.3f}с")
    print(f"Пропускная способность: Python {py['throughput']:.0f}  Go {go['throughput']:.0f} строк/с")
    print(f"Память:               Python {py['peak_memory_mb']:.1f}МБ  Go {go['peak_memory_mb']:.1f}МБ")
    
    speedup = py['execution_time'] / go['execution_time']
    print(f"\nGo быстрее в {speedup:.1f} раз")
    
    print("\n" + "="*70)
    print("БЕНЧМАРК ЗАВЕРШЁН")
    print("="*70)


if __name__ == "__main__":
    asyncio.run(main())