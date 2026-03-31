package main

import (
	"log"

	"github.com/Kialakun/gotradebot/matrix"
	"github.com/mattn/go-tflite"
)

// Machine Learning Model
var model *tflite.Model

// Load ML Model
func loadModel() {
	model = tflite.NewModelFromFile("model.tflite")
	if model == nil {
		log.Fatal("cannot load model")
	}
}

// returns the products for input into ml model
func computeProducts(s, a, b, c, d, e []float64) matrix.M {
	sa := matrix.M{s}.HadamardProduct(matrix.M{a})
	ab := matrix.M{a}.HadamardProduct(matrix.M{b})
	bc := matrix.M{b}.HadamardProduct(matrix.M{c})
	cd := matrix.M{c}.HadamardProduct(matrix.M{d})
	de := matrix.M{d}.HadamardProduct(matrix.M{e})
	return matrix.M{
		s,
		a,
		b,
		c,
		d,
		e,
		sa.HadamardProduct(bc).HadamardProduct(de)[0],
		sa[0],
		matrix.M{s}.HadamardProduct(matrix.M{b})[0],
		matrix.M{s}.HadamardProduct(matrix.M{c})[0],
		matrix.M{s}.HadamardProduct(matrix.M{d})[0],
		matrix.M{s}.HadamardProduct(matrix.M{e})[0],
		ab[0],
		matrix.M{a}.HadamardProduct(matrix.M{c})[0],
		matrix.M{a}.HadamardProduct(matrix.M{d})[0],
		matrix.M{a}.HadamardProduct(matrix.M{e})[0],
		bc[0],
		matrix.M{b}.HadamardProduct(matrix.M{d})[0],
		matrix.M{b}.HadamardProduct(matrix.M{e})[0],
		cd[0],
		matrix.M{c}.HadamardProduct(matrix.M{e})[0],
		de[0],
	}
}

func infer(in matrix.M) (out []float32) {
	// get dimensions of input matrice
	dx, dy := in.GetDimensions()
	// initialize interpreter with model
	interpreter := tflite.NewInterpreter(model, nil)
	// allocate tensors in memmory
	if status := interpreter.AllocateTensors(); status != tflite.OK {
		log.Fatal("cannot allocate tensors")
	}
	// retreive input tensor in order to apply inputs
	input := interpreter.GetInputTensor(0)
	// create temp buffer to store input
	bb := make([]byte, dx*dy)
	for y := 0; y < dy; y++ {
		for x := 0; x < dx; x++ {
			bb[y*dx+x] = byte(in[y][x]) // Flattens matrice into vector and converts to bytes for inference
		}
	}
	// copy temp buffer into input
	input.CopyFromBuffer(bb)
	// predict model output
	if status := interpreter.Invoke(); status != tflite.OK {
		log.Fatal("invoke failed")
	}
	// return results - probability vector
	return interpreter.GetOutputTensor(0).Float32s()
}
