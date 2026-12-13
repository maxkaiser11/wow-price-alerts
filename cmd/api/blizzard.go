package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}


func (app *application) listRulesetsHandler(w http.ResponseWriter, r *http.Request) {
	rulesets, err := app.blizzard.GetRulesets(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, rulesets)
}

func (app *application) listAuctionHousesHandler( w http.ResponseWriter, r *http.Request) {
	params := httprouter.ParamsFromContext(r.Context())

	rulesetID, err := strconv.Atoi(params.ByName("ruleset"))
	if err != nil {
		http.Error(w, "invalid ruleset id", http.StatusBadRequest)
		return
	}

	houses, err := app.blizzard.GetAuctionHouseIndex(r.Context(), rulesetID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, houses)
}

func (app *application) showAuctionHouseHandler(w http.ResponseWriter, r *http.Request) {
	params := httprouter.ParamsFromContext(r.Context())

	rulesetID, err := strconv.Atoi(params.ByName("ruleset"))
	if err != nil {
		http.Error(w, "invalid ruleset id", http.StatusBadRequest)
		return
	}
	houseID, err := strconv.Atoi(params.ByName("house"))
	if err != nil {
		http.Error(w, "invalid house id", http.StatusBadRequest)
		return
	}

	house, err := app.blizzard.GetAuctionHouse(r.Context(), rulesetID, houseID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, house)
}

func (app *application) showItemHandler(w http.ResponseWriter, r *http.Request) {
	params := httprouter.ParamsFromContext(r.Context())
	itemID, err := strconv.Atoi(params.ByName("id"))
		if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	item, err := app.blizzard.GetItem(r.Context(), itemID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	writeJSON(w, http.StatusOK, item)
}
