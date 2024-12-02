package cli

import (
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/gocarina/gocsv"
	"github.com/nmaupu/airbnb-invoice-generator/model"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string

	csvFile            string
	csvInvoiceFirstNum int
	csvOutputDirectory string

	generateDate              string
	generateInvoiceNum        int
	generateTotalNightsPrice  float64
	generateCleaningFee       float64
	generateNbNights          int
	generateIncludeServiceFee bool
	generateGuest             string
	generateRef               string
	generateOutputDir         string

	rootCmd = &cobra.Command{
		Use:   "airbnb-invoice-generator",
		Short: "Invoice Generator for Airbnb type of hosting",
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("please choose a command to execute")
		},
	}

	csvCmd = &cobra.Command{
		Use:          "csv",
		Short:        "Batch generate invoice base on CSV extract",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			config := viper.Get("config").(*model.Config)

			// CSV file
			csvFile, err := os.OpenFile(csvFile, os.O_RDONLY, os.ModePerm)
			if err != nil {
				return err
			}
			defer csvFile.Close()

			entries := []*model.CsvEntry{}
			err = gocsv.UnmarshalFile(csvFile, &entries)
			if err != nil {
				return err
			}

			// entries are most recent to older, so we need to reverse the slice
			slices.Reverse(entries)

			invoiceNum := csvInvoiceFirstNum
			invoices := []model.Invoice{}
			for _, entry := range entries {
				if entry.Type == "Reservation" || entry.Type == "Réservation" {
					stayDuration := entry.EndDate.Sub(entry.StartDate.Time)
					nbNights := int(stayDuration.Hours() / 24)
					nightPrice := (entry.Amount + entry.ServiceFee - entry.CleaningFee) / float64(nbNights)
					invoices = append(invoices, model.NewAirbnbInvoice(
						invoiceNum,
						entry.Date.Time,
						entry.Guest,
						entry.ConfirmationCode,
						entry.Currency,
						nbNights,
						nightPrice,
						entry.CleaningFee,
						entry.ServiceFee,
						true))
					invoiceNum++
				}
			}

			fmt.Println(csvOutputDirectory)

			if err := os.MkdirAll(csvOutputDirectory, 0755); err != nil {
				return err
			}

			for _, invoice := range invoices {
				fmt.Printf("Generating invoice num: %04d (%s - %s - %s)\n",
					invoice.Number,
					invoice.Date.Format("2006-01-02"),
					invoice.Guest,
					invoice.Reference,
				)
				if err := invoice.GeneratePDF(*config, csvOutputDirectory); err != nil {
					fmt.Fprintf(os.Stderr, "Unable to generate invoice for %s, err=%v\n", invoice.Reference, err)
				}
			}

			fmt.Printf("Next invoice number to use: %04d\n", invoiceNum)
			return nil
		},
	}

	generateCmd = &cobra.Command{
		Use:          "generate",
		Short:        "Generate a single invoice",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			config := viper.Get("config").(*model.Config)
			grandTotal := generateTotalNightsPrice + generateCleaningFee
			threePercent := grandTotal * 3 / 100
			serviceFee := threePercent + threePercent*20/100
			date, err := time.Parse("2006-01-02", generateDate)
			if err != nil {
				return err
			}
			invoice := model.NewAirbnbInvoice(
				generateInvoiceNum,
				date,
				generateGuest,
				generateRef,
				"EUR",
				generateNbNights,
				generateTotalNightsPrice/float64(generateNbNights),
				generateCleaningFee,
				serviceFee,
				generateIncludeServiceFee)

			return invoice.GeneratePDF(*config, ".")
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
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVarP(&cfgFile, FlagConfig, "c", "config.yaml", "Configuration file to use")
	viper.BindPFlag(FlagConfig, rootCmd.PersistentFlags().Lookup(FlagConfig))

	{ // csv command
		csvCmd.Flags().StringVarP(&csvFile, FlagCsvFile, "f", "airbnb.csv", "CSV file to use to generate invoices from")
		viper.BindPFlag(FlagCsvFile, csvCmd.Flags().Lookup(FlagCsvFile))

		csvCmd.Flags().IntVar(&csvInvoiceFirstNum, FlagCsvFirstNumInvoice, 1, "Number to start from to generate invoices (given number included)")
		viper.BindPFlag(FlagCsvFirstNumInvoice, csvCmd.Flags().Lookup(FlagCsvFirstNumInvoice))

		csvCmd.Flags().StringVarP(&csvOutputDirectory, FlagCsvOutputDirectory, "o", "output", "Output directory to use to generate invoices")
		viper.BindPFlag(FlagCsvOutputDirectory, csvCmd.Flags().Lookup(FlagCsvOutputDirectory))
	}

	{ // generate cmd
		generateCmd.Flags().StringVarP(&generateDate, FlagGenerateDate, "d", time.Now().Format("2006-01-02"), "Date of the invoice")
		viper.BindPFlag(FlagGenerateDate, csvCmd.Flags().Lookup(FlagGenerateDate))

		generateCmd.Flags().IntVarP(&generateInvoiceNum, FlagGenerateInvoiceNum, "i", 1, "Invoice number")
		viper.BindPFlag(FlagGenerateInvoiceNum, csvCmd.Flags().Lookup(FlagGenerateInvoiceNum))

		generateCmd.Flags().Float64VarP(&generateTotalNightsPrice, FlagGenerateTotalNightsPrice, "t", 0, "Total price for all the stay (cleaning fee not included)")
		viper.BindPFlag(FlagGenerateTotalNightsPrice, csvCmd.Flags().Lookup(FlagGenerateTotalNightsPrice))

		generateCmd.Flags().Float64VarP(&generateCleaningFee, FlagGenerateCleaningFee, "m", 40, "Cleaning fee")
		viper.BindPFlag(FlagGenerateCleaningFee, csvCmd.Flags().Lookup(FlagGenerateCleaningFee))

		generateCmd.Flags().IntVarP(&generateNbNights, FlagGenerateNbNights, "n", 2, "Number of nights")
		viper.BindPFlag(FlagGenerateNbNights, csvCmd.Flags().Lookup(FlagGenerateNbNights))

		generateCmd.Flags().BoolVarP(&generateIncludeServiceFee, FlagGenerateIncludeServiceFee, "s", false, "Whether or not to include service fee in the generated invoice")
		viper.BindPFlag(FlagGenerateNbNights, csvCmd.Flags().Lookup(FlagGenerateNbNights))

		generateCmd.Flags().StringVarP(&generateGuest, FlagGenerateGuest, "g", "", "Guest name")
		viper.BindPFlag(FlagGenerateGuest, csvCmd.Flags().Lookup(FlagGenerateGuest))

		generateCmd.Flags().StringVarP(&generateRef, FlagGenerateReference, "r", "", "Reference to use")
		viper.BindPFlag(FlagGenerateReference, csvCmd.Flags().Lookup(FlagGenerateReference))
	}

	rootCmd.AddCommand(csvCmd)
	rootCmd.AddCommand(generateCmd)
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
