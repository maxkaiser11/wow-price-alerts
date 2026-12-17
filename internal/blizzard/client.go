package blizzard

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"golang.org/x/oauth2/clientcredentials"
)

type Client struct {
	http   *http.Client
	region string
}

type RulesetIndex struct {
	Rulesets []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"rulesets"`
}

type Auction struct {
	ID   int64 `json:"id"`
	Item struct {
		ID int `json:"id"`
	} `json:"item"`
	Buyout   int64  `json:"buyout"` // copper; 0 if bid-only
	Bid      int64  `json:"bid"`
	Quantity int    `json:"quantity"`
	TimeLeft string `json:"time_left"`
}

type AuctionHouseIndex struct {
	Auctions []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"auctions"`
}

type Item struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Level   int    `json:"level"`
	Quality struct {
		Type string `json:"type"` // e.g. "EPIC"
		Name string `json:"name"`
	} `json:"quality"`
	ItemClass struct {
		Name string `json:"name"`
	} `json:"item_class"`
	SellPrice int64 `json:"sell_price"` // vendor price in copper
}

type AuctionHouse struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Auctions []Auction `json:"auctions"`
}

func NewClient(clientID, clientSecret, region string) *Client {
	conf := &clientcredentials.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenURL:     "https://oauth.battle.net/token",
	}
	return &Client{
		http:   conf.Client(context.Background()),
		region: region,
	}
}

func (c *Client) get(ctx context.Context, kind, path string, out any) error {
	url := fmt.Sprintf("https://%s.api.blizzard.com%s?namespace=%s-forever-%s&locale=en_GB", c.region, path, kind, c.region)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("blizzard api %s: %s", path, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) GetRulesets(ctx context.Context) (*RulesetIndex, error) {
	var idx RulesetIndex
	err := c.get(ctx, "dynamic", "/data/wow/ruleset/index", &idx)
	return &idx, err
}


func (c *Client) GetAuctionHouseIndex(ctx context.Context, ruelsetID int) (*AuctionHouseIndex, error) {
	var idx AuctionHouseIndex
	err := c.get(ctx, "dynamic", fmt.Sprintf("/data/wow/ruleset/%d/auctions/", ruelsetID), &idx)
	return &idx, err
}


func (c *Client) GetAuctionHouse(ctx context.Context, rulesetID, houseID int) (*AuctionHouse, error) {
	var ah AuctionHouse
	err := c.get(ctx, "dynamic", fmt.Sprintf("/data/wow/ruleset/%d/auctions/%d", rulesetID, houseID), &ah)
	return &ah, err
}


func (c *Client) GetItem(ctx context.Context, itemID int) (*Item, error) {
	var item Item
	err := c.get(ctx, "static", fmt.Sprintf("/data/wow/item/%d", itemID), &item)
	return &item, err
}
