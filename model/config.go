package model

import (
	"fmt"
	"time"
)

type Config struct {
	InvoiceDate   time.Time `mapstructure:"invoiceDate"`
	Title         string    `mapstructure:"title"`
	InvoicePrefix string    `mapstructure:"invoicePrefix"`

	From    From    `mapstructure:"from"`
	Listing Listing `mapstructure:"listing"`
	Footer  Footer  `mapstructure:"footer"`
}

type From struct {
	Name     string `mapstructure:"name"`
	Address  string `mapstructure:"address"`
	PostCode string `mapstructure:"postCode"`
	City     string `mapstructure:"city"`
	Phone    string `mapstructure:"phone"`
	Email    string `mapstructure:"email"`
}

type Listing struct {
	Address  string `mapstructure:"address"`
	PostCode string `mapstructure:"postCode"`
	City     string `mapstructure:"city"`
}

type Footer struct {
	CompanyType    string `mapstructure:"companyType"`
	CompanySiret   string `mapstructure:"companySiret"`
	CompanyNAFCode string `mapstructure:"companyNAFCode"`
}

func (f Footer) String() string {
	return fmt.Sprintf("%s - SIRET: %s - NAF-APE: %s",
		f.CompanyType,
		f.CompanySiret,
		f.CompanyNAFCode,
	)
}
