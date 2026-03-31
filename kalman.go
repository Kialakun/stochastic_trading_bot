package main

import (
	"github.com/Kialakun/gotradebot/algo"
	"github.com/Kialakun/gotradebot/matrix"
)

var UKF = algo.UKF{
	Alpha: 0.1,
	Beta:  2,
	Kappa: 0,
	X: matrix.M{
		{0.1},
		{0},
		{0},
	},
	P: matrix.M{
		{0.1, 0, 0},
		{0, 0.1, 0},
		{0, 0, 0.1},
	},
	Q: matrix.M{
		{100., 0, 0},
		{0, 100., 0},
		{0, 0, 100.},
	},
}

<<<<<<< HEAD
func NextUKF(z float64, timestamp int64, alpha float64, R float64, u algo.UKF) algo.UKF {
	q := (u.X[0][0] - z) * alpha
	return u.PolynomialEstimator(z, R, matrix.NewDiagonalMatrix(3, 3).X(matrix.M{{q * q}}), timestamp)
=======
func NextUKF(previous algo.UKF, z float64, timestamp int64, alpha float64, R float64) algo.UKF {
	q := (previous.X[0][0] - z) * alpha
	return previous.PolynomialEstimator(z, R, matrix.NewDiagonalMatrix(3, 3).X(matrix.M{{q * q}}), timestamp)
>>>>>>> 6ec500845c501c64ddbeb62be9f7cbc172ff5a85
}
