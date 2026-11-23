package main

import (
	"fmt"
	"net/http"

	"github.com/loveyourstack/lys"
	"github.com/loveyourstack/lys-ref/internal/stores/plos/plosdoc"
	"github.com/loveyourstack/lys/lyserr"
)

func (srvApp *httpServerApplication) plosFtsSearch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// read q param
	q := r.URL.Query().Get("q")
	if q == "" {
		lys.HandleUserError(lyserr.User{Message: "query param is missing"}, w)
		return
	}

	// perform full-text search
	plosDocStore := plosdoc.Store{Db: srvApp.Db}
	results, err := plosDocStore.FtsSearch(ctx, q)
	if err != nil {
		lys.HandleError(ctx, fmt.Errorf("plosDocStore.FtsSearch failed: %w", err), srvApp.Logger, w)
		return
	}

	// success
	resp := lys.StdResponse{
		Status: lys.ReqSucceeded,
		Data:   results,
	}
	lys.JsonResponse(resp, http.StatusOK, w)
}
