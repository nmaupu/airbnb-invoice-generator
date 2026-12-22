package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-pdf/fpdf"
	"github.com/nmaupu/airbnb-invoice-generator/model"
	"github.com/spf13/viper"
)

func TestCSVInvoiceLinenFee(t *testing.T) {
	oldFile, oldOutput := csvFile, csvOutputDirectory
	oldFirstNum, oldIncludeFees := csvInvoiceFirstNum, csvIncludeServiceFees
	oldConfig := viper.Get("config")
	t.Cleanup(func() {
		csvFile, csvOutputDirectory = oldFile, oldOutput
		csvInvoiceFirstNum, csvIncludeServiceFees = oldFirstNum, oldIncludeFees
		viper.Set("config", oldConfig)
		fpdf.SetDefaultCompression(true)
	})
	csvInvoiceFirstNum, csvIncludeServiceFees = 1, true
	viper.Set("config", &model.Config{})
	// Keep the generated PDF's page text readable for assertions.
	fpdf.SetDefaultCompression(false)

	const header = "date,type,confirmation_code,start_date,end_date,guest,currency,amount,service_fee,cleaning_fee"
	const row = "01/02/2026,Reservation,TEST,01/10/2026,01/12/2026,Guest,EUR,190.00,10.00,20.00"
	const linenLabel = "Frais linge"
	for _, tc := range []struct {
		name, column, value, nightlyPrice string
		wantLinen                         bool
	}{
		{name: "nonzero", column: ",linen_fee", value: ",30.00", nightlyPrice: "75.00", wantLinen: true},
		{name: "zero", column: ",linen_fee", value: ",0.00", nightlyPrice: "90.00"},
		{name: "legacy export", nightlyPrice: "90.00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			csvFile = filepath.Join(dir, "airbnb.csv")
			csvOutputDirectory = filepath.Join(dir, "invoices")
			if err := os.WriteFile(csvFile, []byte(header+tc.column+"\n"+row+tc.value+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := csvCmd.RunE(csvCmd, nil); err != nil {
				t.Fatal(err)
			}
			pdf, err := os.ReadFile(filepath.Join(csvOutputDirectory, "2026-01-02-TEST.pdf"))
			if err != nil {
				t.Fatal(err)
			}
			if got := bytes.Contains(pdf, []byte(linenLabel)); got != tc.wantLinen {
				t.Errorf("invoice contains %q: got %t, want %t", linenLabel, got, tc.wantLinen)
			}
			if tc.wantLinen && !bytes.Contains(pdf, []byte("(30.00 ")) {
				t.Error("invoice is missing the 30.00 linen charge")
			}
			for _, amount := range []string{tc.nightlyPrice, "190.00"} {
				if !bytes.Contains(pdf, []byte("("+amount+" ")) {
					t.Errorf("invoice is missing amount %s", amount)
				}
			}
		})
	}
}
