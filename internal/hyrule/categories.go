package hyrule

import (
	"encoding/json"
	"net/http"
)

type Category struct {
	Category        string   `json:"category"`
	CommonLocations []string `json:"common_locations"`
	Description     string   `json:"description"`
	Dlc             bool     `json:"dlc"`
	Drops           []string `json:"drops"`
	Id              int      `json:"id"`
	Image           string   `json:"image"`
	Name            string   `json:"name"`
}

type CategoriesResponse struct {
	Data []Category `json:"data"`
}

func (c *Client) GetCategory(categoryQuery string) (CategoriesResponse, error) {
	request, err := http.NewRequest("GET", c.BaseUrl+"/compendium/category/"+categoryQuery, nil)
	if err != nil {
		return CategoriesResponse{}, err
	}

	response, err := c.Client.Do(request)
	if err != nil {
		return CategoriesResponse{}, err
	}
	defer response.Body.Close()

	var categoriesResponse CategoriesResponse
	json.NewDecoder(response.Body).Decode(&categoriesResponse)

	return categoriesResponse, nil
}
