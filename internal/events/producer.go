package events

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	writer *kafka.Writer
}

func NewKafkaProducer(brokers []string, topic string) *KafkaProducer {
	return &KafkaProducer{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		},
	}
}

type GameEvent struct {
	Type      string      `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

func (k *KafkaProducer) send(eventType string, payload interface{}) {
	event := GameEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		Payload:   payload,
	}

	bytes, err := json.Marshal(event)
	if err != nil {
		log.Printf("Failed to marshal event: %v", err)
		return
	}

	err = k.writer.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte(eventType), // Partition by event type or game ID?
			Value: bytes,
		},
	)
	if err != nil {
		log.Printf("Failed to write to kafka: %v", err)
	}
}

func (k *KafkaProducer) SendGameStart(gameID, p1, p2 string) {
	k.send("GameStart", map[string]string{
		"gameId": gameID,
		"p1":     p1,
		"p2":     p2,
	})
}

func (k *KafkaProducer) SendMove(gameID, playerID string, col int) {
	k.send("MoveMade", map[string]interface{}{
		"gameId":   gameID,
		"playerId": playerID,
		"column":   col,
	})
}

func (k *KafkaProducer) SendGameEnd(gameID, winnerID string, reason string) {
	k.send("GameEnd", map[string]string{
		"gameId":   gameID,
		"winnerId": winnerID,
		"reason":   reason,
	})
}

func (k *KafkaProducer) Close() {
	if k.writer != nil {
		k.writer.Close()
	}
}
