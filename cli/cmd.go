package cli

import (
	"fmt"
	"os"
	"slices"

	"github.com/gocarina/gocsv"
	"github.com/nmaupu/airbnb-invoice-generator/model"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile         string
	csvFile         string
	invoiceFirstNum int
	outputDirectory string

	rootCmd = &cobra.Command{
		Use:          "airbnb-invoice-generator",
		Short:        "Invoice Generator for Airbnb type of hosting",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			config := viper.Get("config").(*model.Config)
			nextInvoiceNum := viper.GetInt("nextInvoiceNum")
			invoices := viper.Get("invoices").([]model.Invoice)
			outDir := viper.GetString(FlagOutputDirectory)

			fmt.Println(outDir)

			if err := os.MkdirAll(outDir, 0755); err != nil {
				return err
			}

			for _, invoice := range invoices {
				fmt.Printf("Generating invoice num: %04d (%s - %s - %s)\n",
					invoice.Number,
					invoice.Date.Format("2006-01-02"),
					invoice.Guest,
					invoice.Reference,
				)
				if err := invoice.GeneratePDF(*config, outDir); err != nil {
					fmt.Fprintf(os.Stderr, "Unable to generate invoice for %s, err=%v\n", invoice.Reference, err)
				}
			}

			fmt.Printf("Next invoice number to use: %04d\n", nextInvoiceNum)
			return nil
		},
	}
)

func initConfig() {
	var err error
	if cfgFile == "" {
		fmt.Fprint(os.Stderr, "Please specify --config parameter")
		os.Exit(1)
	}

	viper.SetConfigFile(cfgFile)
	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	checkErr(err, "Unable to read configuration file")

	config := model.Config{}
	err = viper.Unmarshal(&config)
	checkErr(err, "Unable to unmarshal configuration file")

	viper.Set("config", &config)

	// CSV file
	csvFile, err := os.OpenFile(csvFile, os.O_RDONLY, os.ModePerm)
	checkErr(err, "Unable to read CSV file")
	defer csvFile.Close()

	entries := []*model.CsvEntry{}
	err = gocsv.UnmarshalFile(csvFile, &entries)
	checkErr(err, "Unable to unmarshal CSV file")

	// entries are most recent to older, so we need to reverse the slice
	slices.Reverse(entries)

	invoiceNum := invoiceFirstNum
	invoices := []model.Invoice{}
	for _, entry := range entries {
		if entry.Type == "Reservation" || entry.Type == "Réservation" {
			invoices = append(invoices, model.Invoice{
				Date:      entry.Date.Time,
				Number:    invoiceNum,
				Guest:     entry.Guest,
				Reference: entry.ConfirmationCode,
				Entries:   []model.InvoiceEntry{},
			})
			invoiceNum++
		}
	}
	viper.Set("nextInvoiceNum", invoiceNum)
	viper.Set("invoices", invoices)
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.Flags().StringVarP(&cfgFile, FlagConfig, "c", "config.yaml", "Configuration file to use")
	viper.BindPFlag(FlagConfig, rootCmd.PersistentFlags().Lookup(FlagConfig))

	rootCmd.Flags().StringVar(&csvFile, FlagCsv, "airbnb.csv", "CSV file to use to generate invoices from")
	viper.BindPFlag(FlagCsv, rootCmd.PersistentFlags().Lookup(FlagCsv))

	rootCmd.Flags().IntVar(&invoiceFirstNum, FlagFirstNumInvoice, 1, "Number to start from to generate invoices (given number included)")
	viper.BindPFlag(FlagFirstNumInvoice, rootCmd.Flags().Lookup(FlagFirstNumInvoice))

	rootCmd.Flags().StringVarP(&outputDirectory, FlagOutputDirectory, "o", "output", "Output directory to use to generate invoices")
	viper.BindPFlag(FlagOutputDirectory, rootCmd.Flags().Lookup(FlagOutputDirectory))
}

func Execute() error {
	return rootCmd.Execute()
}

func checkErr(err error, msg string) {
	if err != nil {
		fmt.Printf("%s, err=%v\n", msg, err)
		os.Exit(1)
	}
}
