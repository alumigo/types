package types

func IsCompatible[T any](value any) (result T, ok bool) {

	result, ok = value.(T)
	if ok {
		return result, true
	}

	if any(result) == value {

		return result, true
	}

	return result, false

}
