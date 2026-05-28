package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"zad14/internal/aggregator"

	"github.com/segmentio/kafka-go"
)

// KafkaProducer handles sending aggregated logs to Kafka
type KafkaProducer struct {
	Writer *kafka.Writer
	Topic  string
}

// NewKafkaProducer creates a new Kafka producer
func NewKafkaProducer(brokers []string, topic string) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}

	return &KafkaProducer{
		Writer: writer,
		Topic:  topic,
	}
}

// Start starts the Kafka producer and listens for aggregated data
func (kp *KafkaProducer) Start(ctx context.Context, aggregationChan <-chan *aggregator.WindowAggregation) {
	log.Println("Kafka producer started")

	for {
		select {
		case <-ctx.Done():
			log.Println("Shutting down Kafka producer")
			kp.Writer.Close()
			return
		case agg := <-aggregationChan:
			// Serialize aggregation
			data, err := json.Marshal(agg)
			if err != nil {
				log.Printf("Failed to marshal aggregation: %v", err)
				continue
			}

			// Create message
			msg := kafka.Message{
				Value: data,
				Time:  time.Now(),
			}

			// Write to Kafka
			err = kp.Writer.WriteMessages(ctx, msg)
			if err != nil {
				log.Printf("Failed to write message to Kafka: %v", err)
				continue
			}

			log.Printf("Sent aggregation to Kafka topic %s: %d records", kp.Topic, agg.RecordCount)
		}
	}
}
