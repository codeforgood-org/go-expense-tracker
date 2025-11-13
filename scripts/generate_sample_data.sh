#!/bin/bash
# Generate sample expense data for testing

set -e

BINARY="./expense-tracker"

# Check if binary exists
if [ ! -f "$BINARY" ]; then
    echo "Error: expense-tracker binary not found. Run 'make build' first."
    exit 1
fi

echo "🎲 Generating sample expense data..."
echo

# Sample expenses with realistic data
$BINARY add 52.30 groceries "Weekly grocery shopping at Whole Foods"
$BINARY add 15.75 transport "Uber ride to downtown"
$BINARY add 8.50 food "Coffee and pastry at local cafe"
$BINARY add 125.00 utilities "Monthly electricity bill"
$BINARY add 45.20 groceries "Fresh produce from farmers market"
$BINARY add 30.00 entertainment "Movie tickets for two"
$BINARY add 12.99 food "Lunch at sandwich shop"
$BINARY add 65.00 transport "Monthly bus pass"
$BINARY add 200.00 shopping "New running shoes"
$BINARY add 18.50 food "Dinner at Italian restaurant"
$BINARY add 95.00 utilities "Internet service"
$BINARY add 25.00 health "Vitamin supplements"
$BINARY add 150.00 entertainment "Concert tickets"
$BINARY add 22.40 groceries "Cleaning supplies and toiletries"
$BINARY add 35.00 shopping "Books from bookstore"
$BINARY add 10.00 transport "Parking fee downtown"
$BINARY add 75.50 food "Grocery delivery tip included"
$BINARY add 40.00 health "Gym membership monthly fee"
$BINARY add 28.99 entertainment "Streaming service subscriptions"
$BINARY add 14.25 food "Coffee shop breakfast"

echo
echo "✓ Sample data generation complete!"
echo
echo "Try these commands:"
echo "  $BINARY list"
echo "  $BINARY summary"
echo "  $BINARY filter groceries"
echo "  $BINARY categories"
