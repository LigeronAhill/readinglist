package db

import (
	"context"
	"readinglist/internal/models"
	"strings"
	"unicode"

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
	update := models.Book{
		Author: author,
		Title:  title,
	}
	_, err := gorm.G[models.Book](c.store).Where("id = ?", id).Updates(ctx, update)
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
func (c *Client) Search(ctx context.Context, q string) ([]*models.Book, error) {
	books, err := gorm.G[*models.Book](c.store).
		Raw(
			`
            SELECT * FROM books
            WHERE deleted_at IS NULL AND (
               title LIKE ?
               OR title LIKE ?
               OR title LIKE ?
               OR title LIKE ?
        )`,
			"%"+strings.ToLower(q)+"%", // все строчные
			"%"+strings.ToUpper(q)+"%", // все заглавные
			"%"+capitalize(q)+"%",      // первая заглавная
			"%"+q+"%",
		).
		Find(ctx)
	if err != nil {
		return nil, err
	}
	var result []*models.Book
	for _, book := range books {
		if strings.Contains(strings.ToLower(book.Title), strings.ToLower(q)) {
			result = append(result, book)
		}
	}
	return result, nil
}
func (c *Client) searchGo(ctx context.Context, q string) ([]*models.Book, error) {
	books, err := gorm.G[*models.Book](c.store).Find(ctx)
	if err != nil {
		return nil, err
	}
	var result []*models.Book
	for _, book := range books {
		if strings.Contains(strings.ToLower(book.Title), strings.ToLower(q)) {
			result = append(result, book)
		}
	}
	return result, nil
}
func capitalize(s string) string {
	if s == "" {
		return s
	}

	// Конвертируем строку в руны для работы с Unicode
	runes := []rune(s)

	// Первую руну делаем заглавной
	runes[0] = unicode.ToUpper(runes[0])

	// Остальные руны делаем строчными
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}

	return string(runes)
}
