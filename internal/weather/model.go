package wheather

type WheatherData struct {
	CityName string  `json:"city"`
	Temp_C   float64 `json:"temp_C"`
	Temp_F   float64 `json:"temp_F"`
	Temp_k   float64 `json:"temp_K"`
}

func (w *WheatherData) ConvertToFahrenheit() float64 {
	return (w.Temp_C * 1.8) + 32
}

func (w *WheatherData) ConvertToKelvin() float64 {
	return w.Temp_C + 273.15
}
