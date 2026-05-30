package hyrule

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Entry struct {
	Category        string    `json:"category"`
	CommonLocations []string  `json:"common_locations"`
	Description     string    `json:"description"`
	Dlc             bool      `json:"dlc"`
	Drops           *[]string `json:"drops"`
	Edible          bool      `json:"edible"`
	Id              int       `json:"-"`
	Image           string    `json:"image"`
	Name            string    `json:"name"`
}

type GetAllEntriesResponse struct {
	Data []Entry `json:"data"`
}

type GetEntryResponse struct {
	Data Entry `json:"data"`
}

func (c *Client) GetAllEntries() (GetAllEntriesResponse, error) {
	request, err := http.NewRequest("GET", c.BaseUrl+"/compendium/all", nil)
	if err != nil {
		return GetAllEntriesResponse{}, err
	}

	response, err := c.Client.Do(request)

	if err != nil {
		return GetAllEntriesResponse{}, fmt.Errorf("s123")
	}

	defer response.Body.Close()

	var entryResponse GetAllEntriesResponse
	if err := json.NewDecoder(response.Body).Decode(&entryResponse); err != nil {
		return GetAllEntriesResponse{}, err
	}

	return entryResponse, nil
}

func (c *Client) GetEntry(entryQuery string) (GetEntryResponse, error) {
	request, err := http.NewRequest("GET", c.BaseUrl+"/compendium/entry/"+entryQuery, nil)
	if err != nil {
		return GetEntryResponse{}, fmt.Errorf("test")
	}

	response, err := c.Client.Do(request)
	if err != nil {
		return GetEntryResponse{}, fmt.Errorf("test")
	}

	var entry GetEntryResponse
	if err := json.NewDecoder(response.Body).Decode(&entry); err != nil {
		return GetEntryResponse{}, fmt.Errorf("test")
	}

	return entry, nil
}
