package main

func Add(a, b float32) float32 {
	return a + b
}
func Languages() (string, string, string) {
	return "GO", "Java", "Python"
}
func Get_function_result(a, b float32, fn func(float32, float32) float32) float32 {
	return fn(a, b)
}
