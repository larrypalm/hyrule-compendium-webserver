package hyrule

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type DlcSchrine struct {
	Name   string `json:"name"`
	Puzzle string `json:"puzzle"`
}

type Shrine struct {
	Name   string `json:"name"`
	Puzzle string `json:"puzzle"`
}

type Region struct {
	DlcShrines []DlcSchrine `json:"dlc_shrines"`
	Name       string       `json:"name"`
	Settlement []string     `json:"settlement"`
	Shrines    []Shrine     `json:"shrines"`
}

type RegionResponse struct {
	Data []Region `json:"data"`
}

type GetRegionResponse struct {
	Data Region `json:"data"`
}

func (c *Client) GetRegion(regionQuery string) (Region, error) {
	if regionQuery == "" {
		return Region{}, fmt.Errorf("Region parameter is empty")
	}

	request, err := http.NewRequest("GET", c.BaseUrl+"/regions/"+regionQuery, nil)
	if err != nil {
		return Region{}, fmt.Errorf("Region parameter is empty")
	}

	response, err := c.Client.Do(request)
	if err != nil {
		return Region{}, fmt.Errorf("Region parameter is empty")
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return Region{}, fmt.Errorf("Error")
	}

	var region GetRegionResponse
	if err := json.NewDecoder(response.Body).Decode(&region); err != nil {
		return Region{}, fmt.Errorf("Region parameter is empty")
	}

	return region.Data, nil
}

func (c *Client) GetAllRegions() ([]Region, error) {
	request, err := http.NewRequest("GET", c.BaseUrl+"/regions/all", nil)
	if err != nil {
		return nil, fmt.Errorf("could not get all regions: %w", err)
	}

	response, err := c.Client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("could not get all regions: %w", err)
	}

	var regionResponse RegionResponse
	if err := json.NewDecoder(response.Body).Decode(&regionResponse); err != nil {
		return nil, fmt.Errorf("could not get all regions: %w", err)
	}

	return regionResponse.Data, nil
}
