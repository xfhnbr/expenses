package spendingproducer

import (
	"fmt"

	"github.com/segmentio/kafka-go"
)

type SpendingProducer struct {
	writer *kafka.Writer
}

func NewSpendingProducer(host string, port int, topic string) *SpendingProducer {
	return &SpendingProducer{
		writer: &kafka.Writer{
			Addr:  kafka.TCP(fmt.Sprintf("%s:%d", host, port)),
			Topic: topic,
		},
	}
}
