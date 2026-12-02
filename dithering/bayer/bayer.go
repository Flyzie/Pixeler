package bayer

import (
	"image"

	"gonum.org/v1/gonum/mat"
)

func BayerMatrix(n int) *mat.Dense {
	if n == 0 {
		return mat.NewDense(1, 1, []float64{
			0, 2,
			3, 1})
	}

	prev := BayerMatrix(n - 1)

	rows, cols := prev.Dims()
	result := mat.NewDense(rows*2, cols*2, nil)

	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			v := 4 * prev.At(y, x)

			result.Set(y, x, v)

			result.Set(y, x+cols, v+2)

			result.Set(y+rows, x, v+3)

			result.Set(y+rows, x+cols, v+1)
		}
	}

	return result
}

func QuantizeBayer(img image.RGBA, n int) {

}
