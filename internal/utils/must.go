package utils

//Util for boiler code and return an entity not to check errors every time

func Must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
