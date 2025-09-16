package weather

type Unit string

const (
	UnitMetric   Unit = "metric"   // C, km/h, mm
	UnitImperial Unit = "imperial" // F, mph, inch
)

type CurrentResponse struct {
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Timezone   string  `json:"timezone"`
	Unit       Unit    `json:"unit"`
	Temperature float64 `json:"temperature"`
	FeelsLike   float64 `json:"feels_like"`
	Humidity    float64 `json:"humidity"`
	Precip      float64 `json:"precipitation"`
	WindSpeed   float64 `json:"wind_speed"`
	WindDir     float64 `json:"wind_direction"`
}

type ForecastDay struct {
	Date       string  `json:"date"`
	TMax       float64 `json:"t_max"`
	TMin       float64 `json:"t_min"`
	PrecipSum  float64 `json:"precip_sum"`
}

type ForecastResponse struct {
	Latitude  float64      `json:"latitude"`
	Longitude float64      `json:"longitude"`
	Timezone  string       `json:"timezone"`
	Unit      Unit         `json:"unit"`
	Days      []ForecastDay `json:"days"`
}
