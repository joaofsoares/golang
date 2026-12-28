package list_ops

type IntList []int

func (s IntList) Foldl(fn func(int, int) int, initial int) int {
	for i := 0; i < len(s); i += 1 {
		initial = fn(initial, s[i])
	}

	return initial
}

func (s IntList) Foldr(fn func(int, int) int, initial int) int {
	size := len(s)

	if size == 0 {
		return initial
	}

	for i := size - 1; i >= 0; i -= 1 {
		initial = fn(s[i], initial)
	}

	return initial
}

func (s IntList) Filter(fn func(int) bool) IntList {
	answer := make([]int, 0)
	for _, v := range s {
		if fn(v) {
			answer = append(answer, v)
		}
	}
	return answer
}

func (s IntList) Length() int {
	counter := 0
	for range s {
		counter += 1
	}
	return counter
}

func (s IntList) Map(fn func(int) int) IntList {
	newList := make([]int, 0)
	for _, v := range s {
		newValue := fn(v)
		newList = append(newList, newValue)
	}
	return newList
}

func (s IntList) Reverse() IntList {
	reverseList := make([]int, 0)

	for i := len(s) - 1; i >= 0; i -= 1 {
		reverseList = append(reverseList, s[i])
	}

	return reverseList
}

func (s IntList) Append(lst IntList) IntList {
	return append(s, lst...)
}

func (s IntList) Concat(lists []IntList) IntList {
	newList := make([]int, 0)

	for _, values := range lists {
		for _, value := range values {
			newList = append(newList, value)
		}
	}

	return newList
}
