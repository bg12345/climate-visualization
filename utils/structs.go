package utils

import "climate-visualization/models"

type GeoCodingResponse struct {
	Results []struct {
		ID          int     `json:"id"`
		Name        string  `json:"name"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		Elevation   float64 `json:"elevation"`
		FeatureCode string  `json:"feature_code"`
		CountryCode string  `json:"country_code"`
		Admin1ID    int     `json:"admin1_id"`
		Timezone    string  `json:"timezone"`
		Population  int     `json:"population"`
		CountryID   int     `json:"country_id"`
		Country     string  `json:"country"`
		Admin1      string  `json:"admin1"`
	} `json:"results"`
	GenerationTimeMS float64 `json:"generationtime_ms"`
}

func (g *GeoCodingResponse) ToLocationModel() models.LocationData {
	
	if g == nil || len(g.Results) == 0 {
		return models.LocationData{}
	}

	result := g.Results[0]
	latitude := result.Latitude
	longitude := result.Longitude
	elevation := result.Elevation
	population := result.Population

	return models.LocationData{
		Name:        result.Name,
		Latitude:    &latitude,
		Longitude:   &longitude,
		Elevation:   &elevation,
		FeatureCode: result.FeatureCode,
		CountryCode: result.CountryCode,
		Timezone:    result.Timezone,
		Population:  &population,
		Country:     result.Country,
	}
}
