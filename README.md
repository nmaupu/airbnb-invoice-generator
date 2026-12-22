This repository is private and should remain like this!

# Airbnb Invoice Generator

Generate invoices base on CSV's transactions extract.

# Usage

Extract CSV from Airbnb website (`Menu > Earnings > Show All Paid > Get CSV report`)

Replace the header with the line matching your export's column count.

For the 2026 export (27 columns):

```csv
date,arriving_by_date,type,confirmation_code,booking_status,booking_date,start_date,end_date,nights,guest,contact_number,adults,children,infants,listing,details,reference_code,currency,amount,paid_out,service_fee,fast_pay_fee,cleaning_fee,linen_fee,gross_earnings,occupancy_taxes,earnings_year
```

For older exports (21 columns):

```csv
date,arriving_by_date,type,confirmation_code,booking_date,start_date,end_date,nights,guest,listing,details,reference_code,currency,amount,paid_out,service_fee,fast_pay_fee,cleaning_fee,gross_earnings,occupancy_taxes,earnings_year
```

## Field details

- `Date`: When the transaction was sent
- `Arriving by date`: An estimate based on average processing time for your payout method
- `Type`: Description of the transaction, ex. Reservation, Experience, Adjustment
- `Confirmation code`: Airbnb's unique identifier for the reservation
- `Booking date`: When the guest booked the reservation
- `Start date`: For reservations
- `End date`: For reservations
- `Nights`: For reservations
- `Guest`: For reservations
- `Listing`: For reservations
- `Details`: Your payout method for money received, or a description for any money that's owed
- `Reference code`: This may be provided by the processor or your payment provider
- `Currency`: Paid amounts are based on your payout method. Any other currency reflects your listing currency when the payout was created.
- `Amount`: The amount you receive for an individual transaction
- `Paid out`: The total sent to you, ex: for multiple payouts in a batch
- `Service fee`: 3% deducted for reservations
- `Fast pay fee`: 1.5% deduction (max. $15 USD, including tax if applicable)
- `Cleaning fee`: Only if you charge this to guests
- `Linen fee`: Shown as a separate line on CSV-generated invoices when nonzero. It's deducted from the accommodation line so the invoice total stays the same.
- `Gross earnings`: The amount before any deductions, like taxes or fees
- `Occupancy taxes`: Taxes collected for your jurisdiction(s)
- `Earnings year`: For tax purposes
