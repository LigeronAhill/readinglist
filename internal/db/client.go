package db

import (
	"context"
	"readinglist/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Client struct {
	store *gorm.DB
}

func New(ctx context.Context, file string) (*Client, error) {
	store, err := gorm.Open(sqlite.Open(file), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	store.AutoMigrate(&models.Book{})
	return &Client{store}, nil
}

func (c *Client) Create(ctx context.Context, title, author string) (*models.Book, error) {
	created := models.Book{
		Author: author,
		Title:  title,
	}
	err := gorm.G[models.Book](c.store).Create(ctx, &created)
	if err != nil {
		return nil, err
	}
	return &created, nil
}

func (c *Client) Get(ctx context.Context, id string) (*models.Book, error) {
	book, err := gorm.G[*models.Book](c.store).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, err
	}
	return book, nil
}
func (c *Client) List(ctx context.Context) ([]*models.Book, error) {
	books, err := gorm.G[*models.Book](c.store).Find(ctx)
	if err != nil {
		return nil, err
	}
	return books, nil
}
func (c *Client) Update(ctx context.Context, id, title, author string) error {
	_, err := gorm.G[models.Book](c.store).Where("id = ?", id).Updates(ctx, models.Book{Title: title, Author: author})
	if err != nil {
		return err
	}
	return nil
}
func (c *Client) Delete(ctx context.Context, id string) error {
	_, err := gorm.G[models.Book](c.store).Where("id = ?", id).Delete(ctx)
	if err != nil {
		return err
	}
	return nil
}
