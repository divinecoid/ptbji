package app

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"ptbji/internal/photos"
)

type testSlot struct {
	N    int    `json:"n"`
	File string `json:"file"`
	// Items is what the photo should show, taken from order UJI-NN. Known and
	// empty means an empty table.
	Items []photos.Item `json:"items"`
	Known bool          `json:"known"`
}

type photoOverview struct {
	Training       []photos.File `json:"training"`
	Test           []photos.File `json:"uji"`
	Slots          []testSlot    `json:"slots"`
	TrainingTarget int           `json:"training_target"`
	// Next is what to photograph now; nil when the target is reached or no
	// test orders describe the products.
	Next *photos.Shot `json:"next"`
}

// testOrders reads the UJI-NN orders: what each test photo shows, and from
// that which products there are and how many units of each.
func (a *App) testOrders(ctx context.Context) (map[string][]photos.Item, []photos.Product, error) {
	rows, err := a.db.Query(ctx, `SELECT o.order_no, s.code, s.name, i.qty
		FROM orders o JOIN order_items i ON i.order_id = o.id JOIN skus s ON s.id = i.sku_id
		WHERE o.order_no LIKE 'UJI-%' ORDER BY s.code, o.order_no`)
	if err != nil {
		return nil, nil, err
	}
	contents := map[string][]photos.Item{}
	products := []photos.Product{}
	var no, code, name, last string
	var qty int
	_, err = pgx.ForEachRow(rows, []any{&no, &code, &name, &qty}, func() error {
		contents[no] = append(contents[no], photos.Item{Name: name, Qty: qty})
		if code != last {
			last = code
			products = append(products, photos.Product{Name: name})
		}
		p := &products[len(products)-1]
		p.Max = max(p.Max, qty)
		return nil
	})
	return contents, products, err
}

func (a *App) overview(ctx context.Context) (photoOverview, error) {
	out := photoOverview{TrainingTarget: photos.TrainingTarget}
	var err error
	if out.Training, err = a.photos.List(photos.Training); err != nil {
		return out, err
	}
	if out.Test, err = a.photos.List(photos.Test); err != nil {
		return out, err
	}
	contents, products, err := a.testOrders(ctx)
	if err != nil {
		return out, err
	}
	if plan := photos.Plan(products); len(out.Training) < len(plan) {
		out.Next = &plan[len(out.Training)]
	}
	files := map[int]string{}
	for _, f := range out.Test {
		files[photos.Slot(f.Name)] = f.Name
	}
	for n := 1; n <= photos.TestSlots; n++ {
		items := contents["UJI-"+strings.TrimPrefix(photos.SlotName(n), "uji-")]
		if items == nil {
			items = []photos.Item{}
		}
		// A slot without an order, among slots with one, is the empty table.
		out.Slots = append(out.Slots, testSlot{N: n, File: files[n], Items: items, Known: len(contents) > 0})
	}
	return out, nil
}

func (a *App) listPhotos(c *fiber.Ctx) error {
	out, err := a.overview(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(out)
}

// receivePhoto stores the multipart field "photo".
func (a *App) receivePhoto(c *fiber.Ctx) error {
	header, err := c.FormFile("photo")
	if err != nil || header.Size > photos.MaxBytes {
		return photoError(photos.ErrImage)
	}
	file, err := header.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, photos.MaxBytes+1))
	if err != nil {
		return err
	}
	slot, _ := strconv.Atoi(c.Query("slot"))
	saved, err := a.photos.Save(c.Query("folder"), slot, data)
	if err != nil {
		return photoError(err)
	}
	return c.Status(201).JSON(saved)
}

func (a *App) removePhoto(c *fiber.Ctx) error {
	name, err := url.PathUnescape(c.Params("name"))
	if err != nil {
		return photoError(photos.ErrNotFound)
	}
	if err := a.photos.Remove(c.Params("folder"), name); err != nil {
		return photoError(err)
	}
	return c.JSON(fiber.Map{"removed": name})
}

func photoError(err error) error {
	switch {
	case errors.Is(err, photos.ErrNotFound):
		return fiber.NewError(404, err.Error())
	case errors.Is(err, photos.ErrImage), errors.Is(err, photos.ErrSlot), errors.Is(err, photos.ErrFolder):
		return fiber.NewError(400, err.Error())
	case errors.Is(err, photos.ErrFull):
		return fiber.NewError(409, err.Error())
	}
	return err
}
