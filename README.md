# Coupon Management API - Monk Commerce 2025

## Objective
A high-performance, RESTful API built with Go Fiber and SQLite to manage and apply various discount coupons (Cart-wise, Product-wise, and BxGy) for an e-commerce platform. The system uses the **Strategy Design Pattern** to ensure new coupon types can be added seamlessly without modifying core evaluation logic.

## Implemented Cases
The system fully implements the required coupon types and evaluates them against a provided cart:
* **Cart-wise Strategy:** Applies a percentage discount to the entire cart if the total gross price strictly exceeds a defined threshold.
* **Product-wise Strategy:** Applies a percentage discount to specific product IDs present in the cart.
* **BxGy Strategy:** Evaluates arrays of "buy" products to determine if they meet the quantity criteria, respects repetition limits, and accurately applies 100% discounts to the corresponding "get" products.
* **Expiration Handling:** Coupons are evaluated against a timestamp; expired coupons are automatically rejected.

## Edge Cases Considered 
To maintain the scope of the assignment, the following real-world complexities were analyzed but left unimplemented:
* **The "Cheapest Free" Margin Protection:** In a "Buy 2 Get 1 Free" scenario, the current implementation discounts the specified "Get" product. A robust financial system would dynamically sort the qualifying items and apply the discount to the lowest-priced item to protect merchant margins.
* **Stacking vs. Mutually Exclusive Rules:** The API currently assumes a "Single Best Coupon" rule. It does not support complex stacking (e.g., using a 10% Cart-wise coupon *on top of* a Product-wise coupon).
* **Fractional/Weight-Based Quantities:** The system assumes integer quantities (e.g., 1 laptop). It does not handle float quantities (e.g., 1.5 kg of apples).
* **"Ghost" Get Items:** For BxGy coupons, if the user qualifies for a free item but hasn't added it to their cart, the system simply returns a 0 discount rather than automatically mutating the cart to inject the item.

## Assumptions
To ensure correct functionality within the isolated environment, the following assumptions were made:
* **Price Trust:** The `price` values provided in the incoming cart JSON are trusted as the source of truth. In a production environment, prices must be fetched securely from a Product Catalog DB to prevent client-side tampering.
* **Currency Formatting:** Prices are assumed to be in a base decimal format. 
* **Taxes and Shipping:** Calculations represent gross product discounts. Freight, handling, and tax computations are considered out of scope.
* **BxGy "AND" Condition:** For BxGy coupons with multiple products in the `buy_products` array, the system currently assumes an "AND" condition (the cart must independently satisfy the quantity requirement for *every* product in the array) rather than an aggregate "OR" condition.

## Limitations & Scalability Improvements
* **Database Choice:** SQLite with JSON columns is used for portability and zero-dependency deployment. However, scaling this to handle 80,000+ requests per second would require migrating to PostgreSQL.
* **Floating Point Precision:** Currently, `float64` is used for monetary values. For strict quantitative engineering standards and to prevent floating-point precision loss at scale, financial calculations should be refactored to use integer-based arithmetic (e.g., storing ₹100.50 as `10050` paise).
* **Event-Driven Telemetry:** Currently, coupon applications are not tracked. Integrating a message broker like RabbitMQ would allow asynchronous logging of redemptions without blocking the main API thread.

## Running the API
You need to have Go installed to run this project.

1. Install dependencies:
   ```bash
   go mod tidy
   ```
2. Run the development server:
   ```bash
   go run main.go
   ```
   The API will start on `http://localhost:3000`.

**Note on Binaries:** It is a best practice to **not** commit compiled binaries like `main.exe` into a version control repository. Binaries are platform-specific, can be generated from the source code, and bloat the repository size. For this reason, `*.exe` has been added to the `.gitignore` file.

## Running Tests
To run the automated test suite, use the standard Go test command:
```bash
go test
```