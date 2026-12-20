package clients

import (
	"context"
)

type Artwork struct {
	Date             string  `json:"date"`
	ArtworkID        int     `json:"artwork_id"`
	Title            string  `json:"title"`
	ArtistDisplay    *string `json:"artist_display"`
	DateDisplay      *string `json:"date_display"`
	MediumDisplay    *string `json:"medium_display"`
	Dimensions       *string `json:"dimensions"`
	PlaceOfOrigin    *string `json:"place_of_origin"`
	CreditLine       *string `json:"credit_line"`
	ShortDescription *string `json:"short_description"`
	ImageID          *string `json:"image_id"`
	ImageURL         *string `json:"image_url"`
	SourceURL        *string `json:"source_url"`
}

func (c *Clients) ArtworkToday(ctx context.Context) (*Artwork, error) {
	var a Artwork
	if err := c.getJSON(ctx, c.cfg.Easel+"/api/today", "application/json", &a); err != nil {
		return nil, err
	}
	return &a, nil
}
