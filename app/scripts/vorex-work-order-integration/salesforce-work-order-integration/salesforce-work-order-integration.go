package main

import (
	"context"
	"flag"
	"fmt"
	"jfsentrytech/commons"
	"jfsentrytech/models/salesforce"
	"log"
	"time"

	"golang.org/x/time/rate"

	"github.com/sirupsen/logrus"
)

const (
	SalesforceWorkOrdersIndex = "salesforce_work_orders"
	BatchSize                 = 1000
)

var (
	config  *commons.Config
	logger  *commons.Logger
	elastic *commons.Elastic
	vorex   *commons.Vorex
)

type ElasticSearchResult struct {
	Hits struct {
		Total struct {
			Value int `json:"value"`
		} `json:"total"`
		Hits []struct {
			ID     string                              `json:"_id"`
			Source salesforce.ElasticWorkOrderDocument `json:"_source"`
			Sort   []interface{}                       `json:"sort"`
		} `json:"hits"`
	} `json:"hits"`
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run() error {
	if err := initialize(); err != nil {
		return fmt.Errorf("initialization error: %w", err)
	}
	return execute()
}

func initialize() error {
	configPath := flag.String("config_file", "", "Path of config file")
	logFilePath := flag.String("log_file", "", "Path of log file")
	logLevel := flag.String("log_level", "info", "Log level")
	flag.Parse()

	if *logFilePath == "" || *configPath == "" {
		flag.Usage()
		return fmt.Errorf("please provide required arguments")
	}

	var err error
	config, err = commons.GetConfig(*configPath)
	if err != nil {
		return fmt.Errorf("error initializing config: %w", err)
	}

	elastic, err = commons.GetElastic(config.ElasticConfig)
	if err != nil {
		return fmt.Errorf("error initializing ElasticSearch: %w", err)
	}

	llogLevel, err := logrus.ParseLevel(*logLevel)
	if err != nil {
		return fmt.Errorf("error parsing log level: %w", err)
	}

	logger = commons.GetLogger(*logFilePath, llogLevel)
	vorex = commons.GetVorex(config, logger)

	return nil
}

func execute() error {
	baseQuery := createBaseQuery()
	var searchAfter []interface{}
	for {
		result, err := performSearch(elastic, baseQuery, searchAfter)
		if err != nil {
			return fmt.Errorf("error performing search: %w", err)
		}
		process(result)
		if len(result.Hits.Hits) < BatchSize {
			break
		}
		searchAfter = updateSearchAfter(result)
	}
	return nil
}

func process(result *ElasticSearchResult) {
	limiter := rate.NewLimiter(rate.Every(time.Second), 1)

	for _, hit := range result.Hits.Hits {

		err := limiter.Wait(context.Background())

		if err != nil {
			logger.WithError(err).Error("rate limiter error")
			continue
		}

		postTicket(hit.Source)
	}
}
