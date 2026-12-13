package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheckHandler)
	router.HandlerFunc(http.MethodGet, "/v1/rulesets", app.listRulesetsHandler)
	router.HandlerFunc(http.MethodGet, "/v1/rulesets/:ruleset/auctions", app.listAuctionHousesHandler)
	router.HandlerFunc(http.MethodGet, "/v1/rulesets/:ruleset/auctions/:house", app.showAuctionHouseHandler)
	router.HandlerFunc(http.MethodGet, "/v1/items/:id", app.showItemHandler)

	return router
}
