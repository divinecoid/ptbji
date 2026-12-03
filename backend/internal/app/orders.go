package app

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
)

var (
	skuCodeRe = regexp.MustCompile(`^[A-Z0-9_-]{1,32}$`)
	orderNoRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`)
)

const maxQty = 10000

type orderLine struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

func (a *App) listSKUs(c *fiber.Ctx) error {
	out, err := a.rows(c.Context(), `
		SELECT s.code, s.name, s.barcode, s.active,
		       coalesce(m.sku_codes ? s.code, false) AS in_model
		FROM skus s LEFT JOIN model_versions m ON m.status = 'active'
		ORDER BY s.code`)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (a *App) createSKU(c *fiber.Ctx) error {
	var in struct{ Code, Name, Barcode string }
	if err := parse(c, &in); err != nil {
		return err
	}
	in.Code, in.Name = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if !skuCodeRe.MatchString(in.Code) || strings.EqualFold(in.Code, "unknown") || in.Name == "" {
		return fiber.NewError(400, "kode (A-Z, 0-9, _ atau -) dan nama wajib diisi")
	}
	_, err := a.db.Exec(c.Context(), `INSERT INTO skus (code, name, barcode) VALUES ($1, $2, nullif($3, ''))`,
		in.Code, in.Name, strings.TrimSpace(in.Barcode))
	if isUnique(err) {
		return fiber.NewError(409, "kode SKU sudah ada")
	}
	if err != nil {
		return err
	}
	return c.Status(201).JSON(fiber.Map{"code": in.Code})
}

// insertOrder validates and stores one order inside tx. Repeated SKUs are
// rejected so that a doubled CSV line cannot silently change a quantity.
func insertOrder(ctx context.Context, tx pgx.Tx, orderNo string, lines []orderLine) (int64, error) {
	if !orderNoRe.MatchString(orderNo) {
		return 0, fiber.NewError(400, fmt.Sprintf("nomor order %q tidak valid", orderNo))
	}
	if len(lines) == 0 {
		return 0, fiber.NewError(400, orderNo+": order tidak punya item")
	}
	var id int64
	err := tx.QueryRow(ctx, `INSERT INTO orders (order_no) VALUES ($1) RETURNING id`, orderNo).Scan(&id)
	if isUnique(err) {
		return 0, fiber.NewError(409, orderNo+": nomor order sudah ada")
	}
	if err != nil {
		return 0, err
	}
	seen := map[string]bool{}
	for _, l := range lines {
		if l.Qty <= 0 || l.Qty > maxQty {
			return 0, fiber.NewError(400, fmt.Sprintf("%s: qty %s harus 1-%d", orderNo, l.SKU, maxQty))
		}
		if seen[l.SKU] {
			return 0, fiber.NewError(400, fmt.Sprintf("%s: SKU %s tercantum dua kali", orderNo, l.SKU))
		}
		seen[l.SKU] = true
		tag, err := tx.Exec(ctx, `INSERT INTO order_items (order_id, sku_id, qty)
			SELECT $1, id, $3 FROM skus WHERE code = $2 AND active`, id, l.SKU, l.Qty)
		if err != nil {
			return 0, err
		}
		if tag.RowsAffected() == 0 {
			return 0, fiber.NewError(400, fmt.Sprintf("%s: SKU %q tidak dikenal", orderNo, l.SKU))
		}
	}
	return id, nil
}

func (a *App) createOrder(c *fiber.Ctx) error {
	var in struct {
		OrderNo string      `json:"order_no"`
		Items   []orderLine `json:"items"`
	}
	if err := parse(c, &in); err != nil {
		return err
	}
	err := pgx.BeginFunc(c.Context(), a.db, func(tx pgx.Tx) error {
		_, err := insertOrder(c.Context(), tx, strings.TrimSpace(in.OrderNo), in.Items)
		return err
	})
	if err != nil {
		return err
	}
	return c.Status(201).JSON(fiber.Map{"order_no": strings.TrimSpace(in.OrderNo)})
}

// parseCSV reads "order_no,sku_code,qty" rows, keeping the order of first
// appearance.
func parseCSV(text string) ([]string, map[string][]orderLine, error) {
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(text, "\ufeff")))
	r.FieldsPerRecord = 3
	r.TrimLeadingSpace = true
	header, err := r.Read()
	if err != nil || !slices.Equal(header, []string{"order_no", "sku_code", "qty"}) {
		return nil, nil, errors.New("baris pertama harus: order_no,sku_code,qty")
	}
	var order []string
	lines := map[string][]orderLine{}
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("CSV tidak valid: %w", err)
		}
		no := strings.TrimSpace(rec[0])
		qty, err := strconv.Atoi(strings.TrimSpace(rec[2]))
		if err != nil {
			line, _ := r.FieldPos(2)
			return nil, nil, fmt.Errorf("baris %d: qty %q bukan angka", line, rec[2])
		}
		if _, ok := lines[no]; !ok {
			order = append(order, no)
		}
		lines[no] = append(lines[no], orderLine{SKU: strings.TrimSpace(rec[1]), Qty: qty})
	}
	if len(order) == 0 {
		return nil, nil, errors.New("CSV tidak berisi order")
	}
	return order, lines, nil
}

// importOrders is all or nothing.
func (a *App) importOrders(c *fiber.Ctx) error {
	var in struct {
		CSV string `json:"csv"`
	}
	if err := parse(c, &in); err != nil {
		return err
	}
	numbers, lines, err := parseCSV(in.CSV)
	if err != nil {
		return fiber.NewError(400, err.Error())
	}
	err = pgx.BeginFunc(c.Context(), a.db, func(tx pgx.Tx) error {
		for _, no := range numbers {
			if _, err := insertOrder(c.Context(), tx, no, lines[no]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return c.Status(201).JSON(fiber.Map{"imported": numbers})
}

func (a *App) listOrders(c *fiber.Ctx) error {
	out, err := a.rows(c.Context(), `
		SELECT o.order_no, o.status, o.created_at,
		       count(i.sku_id) AS sku_count, coalesce(sum(i.qty), 0)::bigint AS total_qty
		FROM orders o LEFT JOIN order_items i ON i.order_id = o.id
		GROUP BY o.id ORDER BY o.id DESC LIMIT 200`)
	if err != nil {
		return err
	}
	return c.JSON(out)
}

func (a *App) getOrder(c *fiber.Ctx) error {
	no := c.Params("orderNo")
	var id int64
	var status string
	err := a.db.QueryRow(c.Context(), `SELECT id, status FROM orders WHERE order_no = $1`, no).Scan(&id, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.NewError(404, "order tidak ditemukan")
	}
	if err != nil {
		return err
	}
	items, err := a.rows(c.Context(), `SELECT s.code AS sku, s.name, i.qty
		FROM order_items i JOIN skus s ON s.id = i.sku_id WHERE i.order_id = $1 ORDER BY s.code`, id)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"order_no": no, "status": status, "items": items})
}
