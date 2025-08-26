package ioc

import (
	"github.com/IBM/sarama"
	"github.com/webook-project-go/webook-interactive/events"
	"github.com/webook-project-go/webook-interactive/repository"
	"github.com/webook-project-go/webook-pkgs/logger"
)

func InitConsumer(client sarama.Client, l logger.Logger, repo repository.Interactive) []events.Consumer {
	ReadConsumer := events.NewKafkaArticleReadConsumer(client, l, repo)
	return []events.Consumer{ReadConsumer}
}
