package kafka

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
)

type Consumer struct {
	consumerGroup sarama.ConsumerGroup
	topics        []string
	groupID       string
}

func NewConsumer(groupID string, topics []string) (*Consumer, error) {
	brokerURL := GetKafkaBroker()

	config := sarama.NewConfig()
	config.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Consumer.Group.Session.Timeout = 10 * time.Second
	config.Consumer.Group.Heartbeat.Interval = 3 * time.Second

	consumerGroup, err := sarama.NewConsumerGroup([]string{brokerURL}, groupID, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create consumer group: %w", err)
	}

	return &Consumer{
		consumerGroup: consumerGroup,
		topics:        topics,
		groupID:       groupID,
	}, nil
}

type Message struct {
	Topic     string
	Partition int32
	Offset    int64
	Key       []byte
	Value     []byte
}

type MessageHandler func(message *Message) error

type ConsumerGroupHandler struct {
	handler MessageHandler
}

func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case message := <-claim.Messages():
			if message == nil {
				return nil
			}

			msg := &Message{
				Topic:     message.Topic,
				Partition: message.Partition,
				Offset:    message.Offset,
				Key:       message.Key,
				Value:     message.Value,
			}

			log.Printf("Received message on topic %s [%d] at offset %v: %s",
				msg.Topic, msg.Partition, msg.Offset, string(msg.Value))

			if err := h.handler(msg); err != nil {
				log.Printf("Error handling message: %v", err)
			}

			session.MarkMessage(message, "")

		case <-session.Context().Done():
			return nil
		}
	}
}

func (c *Consumer) StartConsuming(handler MessageHandler) error {
	log.Println("Starting to consume messages...")

	ctx := context.Background()
	consumerHandler := &ConsumerGroupHandler{handler: handler}

	for {
		if err := c.consumerGroup.Consume(ctx, c.topics, consumerHandler); err != nil {
			log.Printf("Error from consumer: %v", err)
			return err
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

func (c *Consumer) Close() {
	if c.consumerGroup != nil {
		c.consumerGroup.Close()
	}
}
