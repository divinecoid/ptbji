package photos

import (
	"slices"
	"strings"
)

// The shot list tells the person with the phone what to arrange for each
// training photo, so the 100 photos cover single products, mixtures, different
// quantities and an empty table. See vault note "Panduan Roboflow".

// Product is one thing that appears in the photos.
type Product struct {
	Name string
	Max  int // physical units available
}

type Item struct {
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

type Shot struct {
	N      int      `json:"n"`
	Total  int      `json:"total"`
	Series string   `json:"series"`
	Items  []Item   `json:"items"` // empty: no product in the photo
	Leave  []string `json:"leave"` // products that must not be in the photo
	Tip    string   `json:"tip"`   // how to vary this photo
}

const (
	seriesSingle = "Seri A: satu jenis barang"
	seriesPair   = "Seri B: campuran 2 jenis"
	seriesMixed  = "Seri C: campuran semua jenis"
	seriesEmpty  = "Seri D: tanpa produk"
	// Second round, from the first 20 test photos: bottle caps taken for a
	// roller or a glue stick, and dark shadows taken for a product.
	seriesCap    = "Tahap 2, seri E: tutup botol terlihat jelas"
	seriesShadow = "Tahap 2, seri F: bayangan besar"
	seriesFull   = "Tahap 2, seri G: susunan penuh"

	singleShots = 24
	pairShots   = 25
	emptyShots  = 5

	capShots    = 16
	shadowShots = 16
	shadowEmpty = 4 // of the shadow shots, with no product at all
)

var tips = []string{
	"Acak posisi barang, jangan berbaris",
	"Putar beberapa barang ke arah yang berbeda",
	"Pakai unit fisik yang lain jika ada",
	"Geser susunan ke bagian lain di dalam foto",
	"Tukar letaknya: yang tadi di atas pindah ke bawah",
	"Ubah sedikit arah cahaya, tanpa bayangan besar",
	"Miringkan beberapa barang, tetap berjarak",
}

// combinations lists every way to take at least one unit of each product, as
// quantities in the order of the products.
func combinations(products []Product) [][]int {
	out := [][]int{{}}
	for _, p := range products {
		var next [][]int
		for _, head := range out {
			for q := 1; q <= p.Max; q++ {
				next = append(next, append(append([]int{}, head...), q))
			}
		}
		out = next
	}
	return out
}

// Plan returns TrainingTarget shots, or nothing if no product is known.
func Plan(products []Product) []Shot {
	var usable []Product
	for _, p := range products {
		if p.Max > 0 {
			usable = append(usable, p)
		}
	}
	if len(usable) == 0 {
		return nil
	}
	plan := make([]Shot, 0, TrainingTarget)
	add := func(series string, chosen []Product, quantities []int) {
		n := len(plan) + 1
		shot := Shot{N: n, Total: TrainingTarget, Series: series, Items: []Item{}, Leave: []string{}, Tip: tips[n%len(tips)]}
		used := map[string]bool{}
		for i, p := range chosen {
			shot.Items = append(shot.Items, Item{Name: p.Name, Qty: quantities[i]})
			used[p.Name] = true
		}
		for _, p := range usable {
			if !used[p.Name] {
				shot.Leave = append(shot.Leave, p.Name)
			}
		}
		plan = append(plan, shot)
	}

	// A: one product at a time, going through its quantities.
	for i := range singleShots {
		p := usable[i*len(usable)/singleShots]
		add(seriesSingle, []Product{p}, []int{i%p.Max + 1})
	}
	// B: every pair in turn.
	var pairs [][]Product
	for i := range usable {
		for _, other := range usable[i+1:] {
			pairs = append(pairs, []Product{usable[i], other})
		}
	}
	for i := 0; i < pairShots && len(pairs) > 0; i++ {
		pair := pairs[i%len(pairs)]
		all := combinations(pair)
		add(seriesPair, pair, all[(i/len(pairs))%len(all)])
	}
	// C: everything together fills what is left before the empty shots.
	all := combinations(usable)
	for i := 0; len(plan) < BaseShots-emptyShots; i++ {
		// A stride spreads small and large quantities over the series.
		add(seriesMixed, usable, all[(i*stride(len(all)))%len(all)])
	}
	// D: the model must also learn what is not a product.
	for i := 0; len(plan) < BaseShots; i++ {
		add(seriesEmpty, nil, nil)
		if i%2 == 0 {
			plan[len(plan)-1].Tip = "Meja kosong"
		} else {
			plan[len(plan)-1].Tip = "Taruh barang lain saja, misalnya lakban atau tangan"
		}
	}

	// E: a bottle with its cap clearly in view, next to one other product.
	bottle := 0
	for i, p := range usable {
		if strings.Contains(strings.ToLower(p.Name), "botol") {
			bottle = i
			break
		}
	}
	others := slices.Delete(slices.Clone(usable), bottle, bottle+1)
	for i := range capShots {
		chosen, quantities := []Product{usable[bottle]}, []int{i%usable[bottle].Max + 1}
		if len(others) > 0 {
			other := others[i%len(others)]
			chosen, quantities = append(chosen, other), append(quantities, i/len(others)%other.Max+1)
		}
		add(seriesCap, chosen, quantities)
		plan[len(plan)-1].Tip = "Putar botol supaya tutupnya terlihat jelas dari atas, dekat barang lain tetapi tidak menempel"
	}
	// F: shadows near and over the products, then shadows alone.
	for i := range shadowShots - shadowEmpty {
		add(seriesShadow, usable, all[(i*stride(len(all))+3)%len(all)])
		plan[len(plan)-1].Tip = "Biarkan bayangan badan atau HP jatuh di dekat barang, sebagian boleh menutupi lantai di sekitarnya"
	}
	for range shadowEmpty {
		add(seriesShadow, nil, nil)
		plan[len(plan)-1].Tip = "Tanpa produk: hanya lantai dengan bayangan HP atau badan yang besar"
	}
	// G: every product at full quantity, tilted.
	maxima := make([]int, len(usable))
	for i, p := range usable {
		maxima[i] = p.Max
	}
	for len(plan) < TrainingTarget {
		add(seriesFull, usable, maxima)
		plan[len(plan)-1].Tip = "Susun semua barang sekaligus, arah acak dan miring, tetap berjarak dan tidak menyentuh tepi foto"
	}
	return plan
}

// stride returns a step that visits all n positions before repeating.
func stride(n int) int {
	for s := 7; ; s++ {
		a, b := s, n
		for b != 0 {
			a, b = b, a%b
		}
		if a == 1 {
			return s
		}
	}
}
