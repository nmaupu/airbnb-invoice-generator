package model

import "time"

type CsvEntry struct {
	Date             CsvDate `csv:"date"`
	ArrivingByDate   CsvDate `csv:"arriving_by_date"`
	Type             string  `csv:"type"`
	ConfirmationCode string  `csv:"confirmation_code"`
	BookingDate      CsvDate `csv:"booking_date"`
	StartDate        CsvDate `csv:"start_date"`
	EndDate          CsvDate `csv:"end_date"`
	Nights           int     `csv:"nights"`
	Guest            string  `csv:"guest"`
	Listing          string  `csv:"listing"`
	Details          string  `csv:"details"`
	ReferenceCode    string  `csv:"reference_code"`
	Currency         string  `csv:"currency"`
	Amount           float64 `csv:"amount"`
	PaidOut          float64 `csv:"paid_out"`
	ServiceFee       float64 `csv:"service_fee"`
	FastPayFee       float64 `csv:"fast_pay_fee"`
	CleaningFee      float64 `csv:"cleaning_fee"`
	LinenFee         float64 `csv:"linen_fee"`
	GrossEarnings    float64 `csv:"gross_earnings"`
	OccupancyTaxes   float64 `csv:"occupancy_taxes"`
	EarningsYear     int     `csv:"earnings_year"`
}

type CsvDate struct {
	time.Time
}

func (c *CsvDate) UnmarshalCSV(csv string) (err error) {
	if csv == "" {
		return nil
	}
	c.Time, err = time.Parse("01/02/2006", csv)
	return err
}
