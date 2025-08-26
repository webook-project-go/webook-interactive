package events

import (
	"context"
	"github.com/IBM/sarama"
	"github.com/webook-project-go/webook-interactive/repository"
	"github.com/webook-project-go/webook-pkgs/logger"
	"github.com/webook-project-go/webook-pkgs/saramax"
	"time"
)

type kafkaArticleReadConsumer struct {
	client sarama.Client
	l      logger.Logger
	repo   repository.Interactive
}

func NewKafkaArticleReadConsumer(client sarama.Client, l logger.Logger, repo repository.Interactive) Consumer {
	return &kafkaArticleReadConsumer{
		client: client,
		l:      l,
		repo:   repo,
	}
}

func (k *kafkaArticleReadConsumer) Start() error {
	consumers, err := sarama.NewConsumerGroupFromClient("interactive", k.client)
	if err != nil {
		k.l.Error("create consumer group failed", logger.Error(err))
		return err
	}
	go func() {
		handler := saramax.NewHandler[ReadEvent](k.l, k.consume)
		err := consumers.Consume(context.Background(), []string{"article_read"}, handler)
		if err != nil {
			k.l.Error("消费循环异常退出", logger.Error(err))
		}
	}()
	return nil
}

func (k *kafkaArticleReadConsumer) BatchStart() error {
	consumer, err := sarama.NewConsumerGroupFromClient("interactive", k.client)
	if err != nil {
		return err
	}

	handler := saramax.NewBatchHandler[ReadEvent](10, time.Second, func(messages []*sarama.ConsumerMessage, events []ReadEvent) error {
		return k.batchConsume(messages, events)
	}, k.l)
	go func() {
		err := consumer.Consume(context.Background(), []string{"article_read"}, handler)
		if err != nil {
			k.l.Error("consume failed", logger.Error(err))
		}
	}()
	return nil
}

func (k *kafkaArticleReadConsumer) consume(msg *sarama.ConsumerMessage, value ReadEvent) error {
	return k.repo.IncrReadCnt(context.Background(), "article", value.AID)
}

func (k *kafkaArticleReadConsumer) batchConsume(messages []*sarama.ConsumerMessage, events []ReadEvent) error {
	if len(events) == 0 {
		return nil
	}
	aids := make([]int64, 0, len(events))
	for _, event := range events {
		aids = append(aids, event.AID)
	}
	return k.repo.BatchIncrRead(context.Background(), "article", aids)
}
