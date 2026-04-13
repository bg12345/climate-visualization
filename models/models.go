package models

import "gorm.io/gorm"

type LocationData struct {
	gorm.Model  `json:"-"`
	Name        string   `gorm:"column:name;type:varchar(255);index;not null" json:"name" redis:"name"`
	Latitude    *float64 `gorm:"column:latitude;type:decimal(10,7);not null" json:"latitude" redis:"latitude"`
	Longitude   *float64 `gorm:"column:longitude;type:decimal(10,7);not null" json:"longitude" redis:"longitude"`
	Elevation   *float64 `gorm:"column:elevation;type:decimal(10,2)" json:"elevation" redis:"elevation"`
	FeatureCode string   `gorm:"column:feature_code;type:varchar(50);index" json:"feature_code" redis:"feature_code"`
	CountryCode string   `gorm:"column:country_code;type:varchar(10);index;not null" json:"country_code" redis:"country_code"`
	Timezone    string   `gorm:"column:timezone;type:varchar(100)" json:"timezone" redis:"timezone"`
	Population  *int     `gorm:"column:population;type:bigint" json:"population" redis:"population"`
	Country     string   `gorm:"column:country;type:varchar(100);index;not null" json:"country" redis:"country"`
}
