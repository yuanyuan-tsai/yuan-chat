package kafka

import (
	"context"
	"time"
	"yuan_chat/internal/config"
	"yuan_chat/pkg/zlog"

	"github.com/segmentio/kafka-go"
)

var ctx = context.Background()

type kafkaService struct {
	Writer    *kafka.Writer
	Reader    *kafka.Reader
	KafkaConn *kafka.Conn
}

var KafkaService = new(kafkaService)

func (k *kafkaService) KafkaInit() {

	// k.CreateTopic()

	kafkaConfig := config.GetConfig().KafkaConfig

	k.Writer = &kafka.Writer{
		Addr:                   kafka.TCP(kafkaConfig.HostPort),
		Topic:                  kafkaConfig.ChatTopic,
		Balancer:               &kafka.Hash{},
		WriteTimeout:           kafkaConfig.Timeout * time.Second,
		RequiredAcks:           kafka.RequireNone,
		AllowAutoTopicCreation: false,
	}

	k.Reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{kafkaConfig.HostPort},
		Topic:          kafkaConfig.ChatTopic,
		CommitInterval: kafkaConfig.Timeout * time.Second,
		GroupID:        "chat",
		StartOffset:    kafka.LastOffset,
	})
}

func (k *kafkaService) KafkaClose() {
	if err := k.Writer.Close(); err != nil {
		zlog.Error(err.Error())
	}
	if err := k.Reader.Close(); err != nil {
		zlog.Error(err.Error())
	}
}

func (k *kafkaService) CreateTopic() {
	kafkaConfig := config.GetConfig().KafkaConfig
	chatTopic := kafkaConfig.ChatTopic

	var err error
	k.KafkaConn, err = kafka.Dial("tcp", kafkaConfig.HostPort)
	if err != nil {
		zlog.Error(err.Error())
	}
	defer k.KafkaConn.Close()

	topicConfig := kafka.TopicConfig{
		Topic:             chatTopic,
		NumPartitions:     kafkaConfig.Partitions,
		ReplicationFactor: 1,
	}

	if err = k.KafkaConn.CreateTopics(topicConfig); err != nil {
		zlog.Error(err.Error())
	}
}
