package commons

import (
	"bytes"
	"context"
	"encoding/json"
	"os"

	elasticsearch "github.com/elastic/go-elasticsearch/v8"
	esapi "github.com/elastic/go-elasticsearch/v8/esapi"
)

type Elastic struct {
	Client  *elasticsearch.Client
	Context context.Context
}

func GetElastic(config ElasticConfig) (*Elastic, error) {
	var cfg elasticsearch.Config
	var err error

	if config.CloudID != "" {
		cfg = elasticsearch.Config{
			CloudID:  config.CloudID,
			Username: config.Username,
			Password: config.Password,
		}
	} else {
		cert, _ := os.ReadFile(config.Cert)
		cfg = elasticsearch.Config{
			Addresses: []string{
				config.URL,
			},
			Username: config.Username,
			Password: config.Password,
			CACert:   cert,
		}
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, err
	}

	return &Elastic{Client: client, Context: context.Background()}, nil
}

func (c *Elastic) CreateDocument(index string, id string, data interface{}) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	req := esapi.IndexRequest{
		Index:      index,
		DocumentID: id,
		Body:       bytes.NewReader(body),
	}

	_, err = req.Do(c.Context, c.Client)
	return err
}

func (c *Elastic) GetDocument(index string, id string) (*esapi.Response, error) {
	req := esapi.GetRequest{
		Index:      index,
		DocumentID: id,
	}

	return req.Do(c.Context, c.Client)
}

func (c *Elastic) UpdateDocument(index string, id string, data map[string]interface{}) error {
	body := map[string]interface{}{
		"doc": data,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req := esapi.UpdateRequest{
		Index:      index,
		DocumentID: id,
		Body:       bytes.NewReader(jsonBody),
	}

	_, err = req.Do(c.Context, c.Client)
	return err
}

func (c *Elastic) DeleteDocument(index string, id string) error {
	req := esapi.DeleteRequest{
		Index:      index,
		DocumentID: id,
	}

	_, err := req.Do(c.Context, c.Client)
	return err
}

func (c *Elastic) Search(index string, query string) (*esapi.Response, error) {
	req := esapi.SearchRequest{
		Index: []string{index},
		Body:  bytes.NewReader([]byte(query)),
	}
	return req.Do(c.Context, c.Client)
}
