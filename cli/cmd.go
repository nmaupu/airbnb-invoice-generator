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

	csvFile               string
	csvInvoiceFirstNum    int
	csvOutputDirectory    string
	csvIncludeServiceFees bool

	generateDate                  string
	generateInvoiceNum            int
	generateInvoiceNumSuffix      string
	generateTotalNightsPrice      float64
	generateCleaningFee           float64
	generateIncludeServiceFee     bool
	generateGuest                 string
	generateRef                   string
	generateOutputDir             string
	generateOccupancyTaxes        float64
	generateDateBegin             string
	generateDateEnd               string
	generateCohostFee             float64
	generateIncludeOccupancyTaxes bool
	generateClientAddress         []string

	rootCmd = &cobra.Command{
		Use:   "airbnb-invoice-generator",
		Short: "Invoice Generator for Airbnb type of hosting",
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("please choose a command to execute")
		},
	}

	csvCmd = &cobra.Command{
		Use:          "csv",
		Short:        "Batch generate invoices based on CSV extract",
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

			// Loading co-host entries
			cohostPayouts := map[string]float64{}
			for _, entry := range entries {
				if entry.Type == "Versement du co-hôte" || entry.Type == "Co-host payout" {
					cohostPayouts[entry.ConfirmationCode] = entry.Amount
				}
			}

			for _, entry := range entries {
				if entry.Type == "Reservation" || entry.Type == "Réservation" {
					cohostPayout, ok := cohostPayouts[entry.ConfirmationCode]
					if !ok {
						cohostPayout = 0
					}
					stayDuration := entry.EndDate.Sub(entry.StartDate.Time)
					nbNights := int(stayDuration.Hours() / 24)
					// Cleaning and linen fees are already included in the reservation amount.
					nightPrice := (entry.Amount + entry.ServiceFee - entry.CleaningFee - entry.LinenFee) / float64(nbNights)
					invoices = append(invoices, model.NewAirbnbInvoice(
						invoiceNum,
						"",
						entry.Date.Time,
						entry.Guest,
						entry.ConfirmationCode,
						entry.Currency,
						nightPrice,
						entry.CleaningFee,
						entry.LinenFee,
						entry.OccupancyTaxes,
						entry.StartDate.Time,
						entry.EndDate.Time,
						entry.ServiceFee,
						cohostPayout,
						csvIncludeServiceFees,
						false))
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
			serviceFee := grandTotal * 3 / 100
			date, err := time.Parse("2006-01-02", generateDate)
			if err != nil {
				return err
			}
			dateBegin, err := time.Parse("2006-01-02", generateDateBegin)
			if err != nil {
				return err
			}
			dateEnd, err := time.Parse("2006-01-02", generateDateEnd)
			if err != nil {
				return err
			}
			stayDuration := dateEnd.Sub(dateBegin).Hours() / 24

			invoice := model.NewAirbnbInvoice(
				generateInvoiceNum,
				generateInvoiceNumSuffix,
				date,
				generateGuest,
				generateRef,
				"EUR",
				generateTotalNightsPrice/float64(stayDuration),
				generateCleaningFee,
				0, // No linen fee for manually generated invoices.
				generateOccupancyTaxes,
				dateBegin,
				dateEnd,
				serviceFee,
				generateCohostFee,
				generateIncludeServiceFee,
				generateIncludeOccupancyTaxes)
			invoice.ClientAddress = generateClientAddress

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

		csvCmd.Flags().BoolVarP(&csvIncludeServiceFees, FlagCsvIncludeServiceFees, "s", true, "Whether or not to include service fees in the invoices (platform and co-host fees)")
		viper.BindPFlag(FlagCsvIncludeServiceFees, csvCmd.Flags().Lookup(FlagCsvIncludeServiceFees))
	}

	{ // generate cmd
		generateCmd.Flags().StringVarP(&generateDate, FlagGenerateDate, "d", time.Now().Format("2006-01-02"), "Date of the invoice")
		viper.BindPFlag(FlagGenerateDate, csvCmd.Flags().Lookup(FlagGenerateDate))

		generateCmd.Flags().IntVarP(&generateInvoiceNum, FlagGenerateInvoiceNum, "i", 1, "Invoice number")
		viper.BindPFlag(FlagGenerateInvoiceNum, csvCmd.Flags().Lookup(FlagGenerateInvoiceNum))

		generateCmd.Flags().StringVar(&generateInvoiceNumSuffix, FlagGenerateInvoiceNumSuffix, "", "Invoice number suffix")
		viper.BindPFlag(FlagGenerateInvoiceNumSuffix, csvCmd.Flags().Lookup(FlagGenerateInvoiceNumSuffix))

		generateCmd.Flags().Float64VarP(&generateTotalNightsPrice, FlagGenerateTotalNightsPrice, "t", 0, "Total price for all the stay (cleaning fee not included)")
		viper.BindPFlag(FlagGenerateTotalNightsPrice, csvCmd.Flags().Lookup(FlagGenerateTotalNightsPrice))

		generateCmd.Flags().Float64VarP(&generateCleaningFee, FlagGenerateCleaningFee, "m", 40, "Cleaning fee")
		viper.BindPFlag(FlagGenerateCleaningFee, csvCmd.Flags().Lookup(FlagGenerateCleaningFee))

		generateCmd.Flags().BoolVarP(&generateIncludeServiceFee, FlagGenerateIncludeServiceFee, "s", false, "Whether or not to include service fee in the generated invoice")
		viper.BindPFlag(FlagGenerateIncludeServiceFee, csvCmd.Flags().Lookup(FlagGenerateIncludeServiceFee))

		generateCmd.Flags().StringVarP(&generateGuest, FlagGenerateGuest, "g", "", "Guest name")
		viper.BindPFlag(FlagGenerateGuest, csvCmd.Flags().Lookup(FlagGenerateGuest))

		generateCmd.Flags().StringVarP(&generateRef, FlagGenerateReference, "r", "", "Reference to use")
		viper.BindPFlag(FlagGenerateReference, csvCmd.Flags().Lookup(FlagGenerateReference))

		generateCmd.Flags().Float64VarP(&generateOccupancyTaxes, FlagGenerateOccupancyTaxes, "o", 0, "Occupancy taxes billed and paid by Airbnb")
		viper.BindPFlag(FlagGenerateOccupancyTaxes, csvCmd.Flags().Lookup(FlagGenerateOccupancyTaxes))

		generateCmd.Flags().StringVar(&generateDateBegin, FlagGenerateDateBegin, "", "First day of the stay")
		viper.BindPFlag(FlagGenerateDateBegin, csvCmd.Flags().Lookup(FlagGenerateDateBegin))

		generateCmd.Flags().StringVar(&generateDateEnd, FlagGenerateDateEnd, "", "Last day of the stay")
		viper.BindPFlag(FlagGenerateDateEnd, csvCmd.Flags().Lookup(FlagGenerateDateEnd))

		generateCmd.Flags().Float64VarP(&generateCohostFee, FlagGenerateCohostFee, "f", 0, "Co-host fee")
		viper.BindPFlag(FlagGenerateCohostFee, csvCmd.Flags().Lookup(FlagGenerateCohostFee))

		generateCmd.Flags().BoolVar(&generateIncludeOccupancyTaxes, FlagGenerateIncludeOccupancyTaxes, false, "Include an entry for the occupancy taxes")
		viper.BindPFlag(FlagGenerateIncludeOccupancyTaxes, csvCmd.Flags().Lookup(FlagGenerateIncludeOccupancyTaxes))

		generateCmd.Flags().StringArrayVar(&generateClientAddress, FlagGenerateClientAddress, nil, "Client address lines (can be used multiple times)")
		viper.BindPFlag(FlagGenerateClientAddress, generateCmd.Flags().Lookup(FlagGenerateClientAddress))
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
