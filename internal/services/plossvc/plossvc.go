package plossvc

import (
	"log/slog"

	"github.com/loveyourstack/lys-ref/internal/connectors/plosapi"
)

type Service struct {
	Client plosapi.Client
	Logger *slog.Logger
}

func NewService(client plosapi.Client, logger *slog.Logger) (svc Service) {

	svcShortname := "plos"

	return Service{
		Client: client,
		Logger: logger.With("svc", svcShortname),
	}
}
