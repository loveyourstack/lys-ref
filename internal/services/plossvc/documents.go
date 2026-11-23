package plossvc

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/loveyourstack/lys-ref/internal/stores/plos/plosdoc"
)

// AddDocuments adds PLOS documents from the API to the DB. If the documents already exist, they are updated; if they are missing, they are inserted.
func (svc Service) AddDocuments(ctx context.Context, db *pgxpool.Pool, titleSearch string, n int) error {

	// select API items
	apiItems, err := svc.Client.GetDocuments(ctx, titleSearch, n)
	if err != nil {
		return fmt.Errorf("svc.Client.GetDocuments failed: %w", err)
	}
	if len(apiItems) == 0 {
		return fmt.Errorf("API returned no items")
	}

	plosDocStore := plosdoc.Store{Db: db}

	// for each API item
	for key, apiItem := range apiItems {

		// upsert it
		err = plosDocStore.Upsert(ctx, apiItem)
		if err != nil {
			return fmt.Errorf("plosDocStore.Upsert failed on key: %v: %w", key, err)
		}
	}

	return nil
}
