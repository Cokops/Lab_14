#!/bin/sh

# Запуск приложения в зависимости от аргумента
if [ "$1" = "collector" ]; then
    echo "Запуск collector..."
    exec ./collector --id=$WORKER_ID --etcd=$ETCD_ENDPOINTS --log-dir=$LOG_DIR --output=$OUTPUT_FILE --window=$AGGREGATION_WINDOW --max-records=$MAX_RECORDS
elif [ "$1" = "coordinator" ]; then
    echo "Запуск coordinator..."
    exec ./coordinator --etcd=$ETCD_ENDPOINTS --log-dir=$LOG_DIR --worker-ttl=$WORKER_TTL
else
    echo "Использование: $0 {collector|coordinator}"
    exit 1
fi