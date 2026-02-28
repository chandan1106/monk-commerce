package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"math"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "modernc.org/sqlite"
)

type CartItem struct {
	ProductID     int     `json:"product_id"`
	Quantity      int     `json:"quantity"`
	Price         float64 `json:"price"`
	TotalDiscount float64 `json:"total_discount"`
}

type Cart struct {
	Items []CartItem `json:"items"`
}

// Coupon matches the structure required by the PDF [cite: 83-109]
type Coupon struct {
	ID             int             `json:"coupon_id"`
	Type           string          `json:"type"`
	Details        json.RawMessage `json:"details"`
	ExpirationDate time.Time       `json:"expiration_date"` // Bonus requirement [cite: 52]
}

type CouponStrategy interface {
	CalculateDiscount(cart *Cart, details []byte) float64
}

//cart wise 
type CartWiseStrategy struct{}

func (s CartWiseStrategy) CalculateDiscount(cart *Cart, details []byte) float64 {
	var d struct {
		Threshold float64 `json:"threshold"`
		Discount  float64 `json:"discount"` 
	}
	json.Unmarshal(details, &d)

	total := 0.0
	for _, item := range cart.Items {
		total += item.Price * float64(item.Quantity)
	}

	if total > d.Threshold {
		discountAmt := total * (d.Discount / 100.0)
		return discountAmt
	}
	return 0
}

//product wise
type ProductWiseStrategy struct{}

func (s ProductWiseStrategy) CalculateDiscount(cart *Cart, details []byte) float64 {
	var d struct {
		ProductID int     `json:"product_id"`
		Discount  float64 `json:"discount"` 
	}
	json.Unmarshal(details, &d)

	discountAmt := 0.0
	for i, item := range cart.Items {
		if item.ProductID == d.ProductID {
			itemDiscount := (item.Price * float64(item.Quantity)) * (d.Discount / 100.0)
			cart.Items[i].TotalDiscount = itemDiscount
			discountAmt += itemDiscount
		}
	}
	return discountAmt
}

//buy x get y
type BxGyStrategy struct{}

func (s BxGyStrategy) CalculateDiscount(cart *Cart, details []byte) float64 {
	var d struct {
		BuyProducts []struct {
			ProductID int `json:"product_id"`
			Quantity  int `json:"quantity"`
		} `json:"buy_products"`
		GetProducts []struct {
			ProductID int `json:"product_id"`
			Quantity  int `json:"quantity"`
		} `json:"get_products"`
		RepetitionLimit int `json:"repition_limit"`
	}
	json.Unmarshal(details, &d)

	// Determine how many complete Buy sets exist in the cart
	minSets := math.MaxInt32
	for _, reqBuy := range d.BuyProducts {
		cartQty := 0
		for _, item := range cart.Items {
			if item.ProductID == reqBuy.ProductID {
				cartQty += item.Quantity
			}
		}
		if reqBuy.Quantity > 0 {
			sets := cartQty / reqBuy.Quantity
			if sets < minSets {
				minSets = sets
			}
		}
	}

	if minSets == 0 || minSets == math.MaxInt32 {
		return 0 
	}

	// Apply repetition limit
	applicableSets := minSets
	if d.RepetitionLimit > 0 && applicableSets > d.RepetitionLimit {
		applicableSets = d.RepetitionLimit
	}

	// Calculate discount for products
	discountAmt := 0.0
	for _, reqGet := range d.GetProducts {
		freeQtyAllowed := applicableSets * reqGet.Quantity
		
		for i, item := range cart.Items {
			if item.ProductID == reqGet.ProductID {
				freeQtyActual := item.Quantity
				if freeQtyActual > freeQtyAllowed {
					freeQtyActual = freeQtyAllowed
				}
				itemDiscount := float64(freeQtyActual) * item.Price
				cart.Items[i].TotalDiscount = itemDiscount
				discountAmt += itemDiscount
			}
		}
	}
	return discountAmt
}

//registry
var strategyRegistry = map[string]CouponStrategy{
	"cart-wise":    CartWiseStrategy{},
	"product-wise": ProductWiseStrategy{},
	"bxgy":         BxGyStrategy{},
}

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite", "./coupons.db")
	if err != nil {
		log.Fatal(err)
	}

    //table creation
	query := `
	CREATE TABLE IF NOT EXISTS coupons (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		type TEXT NOT NULL,
		details TEXT NOT NULL,
		expiration_date DATETIME
	);`
	_, err = db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

//main function and routes
func main() {
	initDB()
	app := fiber.New()

	app.Post("/coupons", createCoupon)
	app.Get("/coupons", getCoupons)
	app.Get("/coupons/:id", getCouponByID)
	app.Put("/coupons/:id", updateCoupon)
	app.Delete("/coupons/:id", deleteCoupon)
	app.Post("/applicable-coupons", getApplicableCoupons)
	app.Post("/apply-coupon/:id", applyCoupon)

	log.Fatal(app.Listen(":3000"))
}

//handlers
func createCoupon(c *fiber.Ctx) error {
	var coupon Coupon
	if err := c.BodyParser(&coupon); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input", "details": err.Error()}) // [cite: 41-42]
	}

	// Set a default expiration of 30 days 
	if coupon.ExpirationDate.IsZero() {
		coupon.ExpirationDate = time.Now().AddDate(0, 1, 0)
	}

	detailsStr := string(coupon.Details)
	res, err := db.Exec("INSERT INTO coupons (type, details, expiration_date) VALUES (?, ?, ?)",
		coupon.Type, detailsStr, coupon.ExpirationDate)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}

	id, _ := res.LastInsertId()
	coupon.ID = int(id)
	return c.Status(201).JSON(coupon)
}

func getCoupons(c *fiber.Ctx) error {
	rows, err := db.Query("SELECT id, type, details, expiration_date FROM coupons")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}
	defer rows.Close()

	var coupons []Coupon
	for rows.Next() {
		var cp Coupon
		var detailsStr string
		rows.Scan(&cp.ID, &cp.Type, &detailsStr, &cp.ExpirationDate)
		cp.Details = json.RawMessage(detailsStr)
		coupons = append(coupons, cp)
	}
	return c.JSON(coupons)
}

func getCouponByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var cp Coupon
	var detailsStr string

	err := db.QueryRow("SELECT id, type, details, expiration_date FROM coupons WHERE id = ?", id).
		Scan(&cp.ID, &cp.Type, &detailsStr, &cp.ExpirationDate)
	if err == sql.ErrNoRows {
		return c.Status(404).JSON(fiber.Map{"error": "Coupon not found"}) 
	}
	cp.Details = json.RawMessage(detailsStr)
	return c.JSON(cp)
}

func updateCoupon(c *fiber.Ctx) error {
	id := c.Params("id")
	var coupon Coupon
	if err := c.BodyParser(&coupon); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	detailsStr := string(coupon.Details)
	_, err := db.Exec("UPDATE coupons SET type = ?, details = ?, expiration_date = ? WHERE id = ?",
		coupon.Type, detailsStr, coupon.ExpirationDate, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}
	return c.JSON(fiber.Map{"message": "Coupon updated successfully"})
}

func deleteCoupon(c *fiber.Ctx) error {
	id := c.Params("id")
	_, err := db.Exec("DELETE FROM coupons WHERE id = ?", id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}
	return c.JSON(fiber.Map{"message": "Coupon deleted successfully"})
}

func getApplicableCoupons(c *fiber.Ctx) error {
	var req struct {
		Cart Cart `json:"cart"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	rows, _ := db.Query("SELECT id, type, details, expiration_date FROM coupons WHERE expiration_date > ?", time.Now())
	defer rows.Close()

	var applicable []fiber.Map
	for rows.Next() {
		var cp Coupon
		var detailsStr string
		rows.Scan(&cp.ID, &cp.Type, &detailsStr, &cp.ExpirationDate)

		strategy, exists := strategyRegistry[cp.Type]
		if !exists {
			continue 
		}

		cartCopy := req.Cart 
		discount := strategy.CalculateDiscount(&cartCopy, []byte(detailsStr))

		if discount > 0 {
			applicable = append(applicable, fiber.Map{
				"coupon_id": cp.ID,
				"type":      cp.Type,
				"discount":  discount,
			})
		}
	}

	return c.JSON(fiber.Map{"applicable_coupons": applicable}) 
}

func applyCoupon(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Cart Cart `json:"cart"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	var cp Coupon
	var detailsStr string
	err := db.QueryRow("SELECT id, type, details, expiration_date FROM coupons WHERE id = ?", id).
		Scan(&cp.ID, &cp.Type, &detailsStr, &cp.ExpirationDate)

	if err == sql.ErrNoRows {
		return c.Status(404).JSON(fiber.Map{"error": "Coupon not found"})
	}
	if time.Now().After(cp.ExpirationDate) {
		return c.Status(400).JSON(fiber.Map{"error": "Coupon is expired"}) 
	}

	strategy, exists := strategyRegistry[cp.Type]
	if !exists {
		return c.Status(500).JSON(fiber.Map{"error": "Unsupported coupon type"})
	}

	// Calculate sets the TotalDiscount on items where applicable
	totalDiscount := strategy.CalculateDiscount(&req.Cart, []byte(detailsStr))

	if totalDiscount == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Coupon conditions not met by cart"}) // [cite: 42]
	}

	totalPrice := 0.0
	for _, item := range req.Cart.Items {
		totalPrice += item.Price * float64(item.Quantity)
	}
    
	//response
	response := fiber.Map{
		"updated_cart": fiber.Map{
			"items":          req.Cart.Items,
			"total_price":    totalPrice,
			"total_discount": totalDiscount,
			"final_price":    totalPrice - totalDiscount,
		},
	}
	return c.JSON(response)
}