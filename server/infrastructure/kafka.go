package infrastructure

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

type Kafka struct {
	Writer *kafka.Writer
	Reader *kafka.Reader
}

func NewKafka(brokers []string, groupID, topic string) *Kafka {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		GroupID:  groupID,
		Topic:    topic,
		MinBytes: 1,
		MaxBytes: 10e6, // 10MB
	})

	return &Kafka{
		Writer: writer,
		Reader: reader,
	}
}

// Publish message
func (k *Kafka) Publish(ctx context.Context, key, value []byte) error {
	return k.Writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: value,
		Time:  time.Now(),
	})
}

// Consume messages (blocking)
func (k *Kafka) StartConsumer(ctx context.Context, handler func([]byte) error) {
	go func() {
		log.Println("🔥 Kafka consumer started")
		for {
			msg, err := k.Reader.ReadMessage(ctx)
			if err != nil {
				log.Println("Kafka read error:", err)
				if ctx.Err() != nil {
					log.Println("Kafka context cancelled, stopping consumer")
					return
				}
				time.Sleep(time.Second)
				continue
			}

			log.Printf("📥 Kafka message received: topic=%s partition=%d offset=%d\n value=%s",
				msg.Topic, msg.Partition, msg.Offset, msg.Value)

			if err := handler(msg.Value); err != nil {
				log.Println("Kafka handler error:", err)
			}
		}
	}()
}
