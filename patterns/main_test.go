package main

import "testing"

func TestGenerateTopLeft(t *testing.T) {

	input := 4

	expected := "#\t\t\t\t\n#\t#\t\t\t\n#\t#\t#\t\t\n#\t#\t#\t#\t\n"

	result := generate(input, TopLeft)

	if result != expected {
		t.Errorf("\nexpected:\n%q\n\ngot:\n%q\n", expected, result)
	}
}

func TestGenerateTopRight(t *testing.T) {

	input := 5

	expected := "\t\t\t\t#\t\n\t\t\t#\t#\t\n\t\t#\t#\t#\t\n\t#\t#\t#\t#\t\n#\t#\t#\t#\t#\t\n"

	result := generate(input, TopRight)

	if result != expected {
		t.Errorf("\nexpected:\n%q\n\ngot:\n%q\n", expected, result)
	}
}

func TestGenerateBottomLeft(t *testing.T) {

	input := 3

	expected := "#\t#\t#\t\n#\t#\t\t\n#\t\t\t\n"

	result := generate(input, BottomLeft)

	if result != expected {
		t.Errorf("\nexpected:\n%q\n\ngot:\n%q\n", expected, result)
	}
}

func TestGenerateBottomRight(t *testing.T) {

	input := 4

	expected := "#\t#\t#\t#\t\n\t#\t#\t#\t\n\t\t#\t#\t\n\t\t\t#\t\n"

	result := generate(input, BottomRight)

	if result != expected {
		t.Errorf("\nexpected:\n%q\n\ngot:\n%q\n", expected, result)
	}
}
