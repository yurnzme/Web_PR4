package main

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
)

type Task1Request struct {
	Ik        float64 `json:"ik"`
	Tf        float64 `json:"tf"`
	Pt        float64 `json:"pt"`
	Sm        float64 `json:"sm"`
	Tm        float64 `json:"tm"`
	Isolation string  `json:"isolation"`
	Material  string  `json:"material"`
}

type Task1Result struct {
	Im   float64 `json:"im"`
	Imp  float64 `json:"imp"`
	Je   float64 `json:"je"`
	Se   float64 `json:"se"`
	Smin float64 `json:"smin"`
}

const (
	UN = 10.0
	CT = 92.0
)

var jeTable = map[string]map[string]map[string]float64{
	"uninsulated": {
		"copper":   {"1000": 2.5, "3000": 2.1, "5000": 1.8},
		"aluminum": {"1000": 1.3, "3000": 1.1, "5000": 1.0},
	},
	"paper": {
		"copper":   {"1000": 3.0, "3000": 2.5, "5000": 2.0},
		"aluminum": {"1000": 1.6, "3000": 1.4, "5000": 1.2},
	},
	"rubber": {
		"copper":   {"1000": 3.5, "3000": 3.1, "5000": 2.7},
		"aluminum": {"1000": 1.9, "3000": 1.7, "5000": 1.6},
	},
}

func getJe(isolation, material string, tm float64) float64 {
	ranges := jeTable[isolation][material]
	if tm <= 1000 {
		return ranges["1000"]
	} else if tm <= 3000 {
		return ranges["3000"]
	}
	return ranges["5000"]
}

func task1Handler(w http.ResponseWriter, r *http.Request) {
	var req Task1Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	je := getJe(req.Isolation, req.Material, req.Tm)
	im := req.Sm / (math.Sqrt(3) * UN * 2)
	imp := im * 2
	se := im / je
	smin := (req.Ik * 1000) * math.Sqrt(req.Tf) / CT

	res := Task1Result{
		Im:   round2(im),
		Imp:  round2(imp),
		Je:   je,
		Se:   round2(se),
		Smin: round2(smin),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

type Task2Request struct {
	Sk  float64 `json:"sk"`
	Usn float64 `json:"usn"`
	Uk  float64 `json:"uk"`
	Snt float64 `json:"snt"`
}

type Task2Result struct {
	Xc float64 `json:"xc"`
	Xt float64 `json:"xt"`
	X  float64 `json:"x"`
	I  float64 `json:"i"`
}

func task2Handler(w http.ResponseWriter, r *http.Request) {
	var req Task2Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	xc := (req.Usn * req.Usn) / req.Sk
	xt := (req.Uk / 100) * (req.Usn * req.Usn / req.Snt)
	x := xc + xt
	i := req.Usn / (math.Sqrt(3) * x)

	res := Task2Result{
		Xc: round2(xc),
		Xt: round2(xt),
		X:  round2(x),
		I:  round2(i),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

type Task3Request struct {
	Rsn   float64 `json:"rsn"`
	Xsn   float64 `json:"xsn"`
	Rsmin float64 `json:"rsmin"`
	Xsmin float64 `json:"xsmin"`
	UkMax float64 `json:"ukMax"`
	Uvn   float64 `json:"uvn"`
	Snomt float64 `json:"snomt"`
	Unn   float64 `json:"unn"`
	L     float64 `json:"l"`
	R0    float64 `json:"r0"`
	X0    float64 `json:"x0"`
}

type Task3Result struct {
	Rl     float64 `json:"rl"`
	Xl     float64 `json:"xl"`
	Xt     float64 `json:"xt"`
	Rsh    float64 `json:"rsh"`
	Xsh    float64 `json:"xsh"`
	Zsh    float64 `json:"zsh"`
	Rshmin float64 `json:"rshmin"`
	Xshmin float64 `json:"xshmin"`
	Zshmin float64 `json:"zshmin"`
	I3norm float64 `json:"i3norm"`
	I2norm float64 `json:"i2norm"`
	I3min  float64 `json:"i3min"`
	I2min  float64 `json:"i2min"`
	Kpr    float64 `json:"kpr"`
}

func task3Handler(w http.ResponseWriter, r *http.Request) {
	var req Task3Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	rl := req.L * req.R0
	xl := req.L * req.X0
	xt := (req.UkMax * req.Uvn * req.Uvn) / (100 * req.Snomt)

	rsh := req.Rsn
	xsh := req.Xsn + xt
	zsh := math.Sqrt(rsh*rsh + xsh*xsh)

	rshmin := req.Rsmin
	xshmin := req.Xsmin + xt
	zshmin := math.Sqrt(rshmin*rshmin + xshmin*xshmin)

	kpr := (req.Unn * req.Unn) / (req.Uvn * req.Uvn)

	i3norm := (req.Unn * 1000) / (math.Sqrt(3) * math.Sqrt(math.Pow(rl+rsh*kpr, 2)+math.Pow(xl+xsh*kpr, 2)))
	i2norm := i3norm * math.Sqrt(3) / 2

	i3min := (req.Unn * 1000) / (math.Sqrt(3) * math.Sqrt(math.Pow(rl+rshmin*kpr, 2)+math.Pow(xl+xshmin*kpr, 2)))
	i2min := i3min * math.Sqrt(3) / 2

	res := Task3Result{
		Rl:     round2(rl),
		Xl:     round2(xl),
		Xt:     round2(xt),
		Rsh:    round2(rsh),
		Xsh:    round2(xsh),
		Zsh:    round2(zsh),
		Rshmin: round2(rshmin),
		Xshmin: round2(xshmin),
		Zshmin: round2(zshmin),
		I3norm: round2(i3norm),
		I2norm: round2(i2norm),
		I3min:  round2(i3min),
		I2min:  round2(i2min),
		Kpr:    round2(kpr*1000) / 1000,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func main() {
	http.HandleFunc("/task1", task1Handler)
	http.HandleFunc("/task2", task2Handler)
	http.HandleFunc("/task3", task3Handler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
