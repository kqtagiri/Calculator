package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func SizeForString(s string) int {
	size := 0
	for range s {
		size++
	}
	return size
}

func CheckSigns(str string) bool { // Проверка на наличие знаков в строке
	for _, char := range str {
		if char == '+' || char == '-' || char == '*' || char == '/' || char == '!' || char == '%' || char == '|' || char == '^' {
			return true
		}
	}
	return false
}

func myPow(numb, base int) int {
	ans := numb
	if base == 0 {
		return 1
	}
	for i := 1; i < base; i++ {
		ans *= numb
	}
	return ans
}

func Factorial(n int) int {
	if n == 1 {
		return 1
	}
	return Factorial(n-1) * n
}

func Calculate(str string) string { // Считает ответ в строке без скобок
	posFirstSign := -1
	posSecondSign := -1
	check1 := false
	check2 := false
	check3 := false
	check4 := false
	for {
		if !CheckSigns(str) {
			return str
		}
		if !check1 { // Приоритет 1: !
			posFirstSign = -1
			posSecondSign = -1
			for index, char := range str {
				if char == '+' || char == '-' || char == '*' || char == '/' || char == '%' || char == '|' || char == '^' {
					posFirstSign = index
				} else if char == '!' {
					posSecondSign = index
					temp, err := strconv.Atoi(str[posFirstSign+1 : index])
					if err != nil {
						panic(err)
					}
					str = str[:posFirstSign+1] + strconv.Itoa(Factorial(temp)) + str[index+1:]
					break
				}
			}
			if posSecondSign == -1 {
				check1 = true
			}
		} else if !check2 { // Приоритет 2: ^ и |
			size := SizeForString(str)
			posFirstSign = -1
			posSecondSign = -1
			for index, char := range str {
				if (char == '+' || char == '-' || char == '*' || char == '/' || char == '%') && posSecondSign == -1 {
					posFirstSign = index
				} else if (char == '|' || char == '^') && posSecondSign == -1 {
					posSecondSign = index
				} else if (char == '+' || char == '-' || char == '*' || char == '/' || char == '%' || char == '|' || char == '^') && posSecondSign != -1 {
					var temp1, temp2 int
					if str[posSecondSign] == '^' {
						temp1, _ = strconv.Atoi(str[posFirstSign+1 : posSecondSign])
					}
					temp2, err := strconv.Atoi(str[posSecondSign+1 : index])
					if err != nil {
						panic(err)
					}
					if str[posSecondSign] == '^' {
						str = str[:posFirstSign+1] + strconv.Itoa(myPow(temp1, temp2)) + str[index:]
					} else {
						str = str[:posSecondSign] + strconv.Itoa(int(math.Sqrt(float64(temp2)))) + str[index:]
					}
					break
				} else if index == size-1 && posSecondSign != -1 {
					var temp1, temp2 int
					if str[posSecondSign] == '^' {
						temp1, _ = strconv.Atoi(str[posFirstSign+1 : posSecondSign])
					}
					temp2, err := strconv.Atoi(str[posSecondSign+1:])
					if err != nil {
						panic(err)
					}
					if str[posSecondSign] == '^' {
						str = str[:posFirstSign+1] + strconv.Itoa(myPow(temp1, temp2))
					} else {
						str = str[:posSecondSign] + strconv.Itoa(int(math.Sqrt(float64(temp2))))
					}
					break
				}
			}
			if posSecondSign == -1 {
				check2 = true
			}
		} else if !check3 { // Приоритет 3: * и / и %
			size := SizeForString(str)
			posFirstSign = -1
			posSecondSign = -1
			for index, char := range str {
				if (char == '+' || char == '-') && posSecondSign == -1 {
					posFirstSign = index
				} else if (char == '*' || char == '/' || char == '%') && posSecondSign == -1 {
					posSecondSign = index
				} else if (char == '+' || char == '-' || char == '*' || char == '/' || char == '%') && posSecondSign != -1 {
					var temp1, temp2 int
					temp1, err := strconv.Atoi(str[posFirstSign+1 : posSecondSign])
					if err != nil {
						panic(err)
					}
					temp2, err = strconv.Atoi(str[posSecondSign+1 : index])
					if err != nil {
						panic(err)
					}
					if str[posSecondSign] == '*' {
						str = str[:posFirstSign+1] + strconv.Itoa(temp1*temp2) + str[index:]
					} else if str[posSecondSign] == '/' {
						str = str[:posFirstSign+1] + strconv.Itoa(temp1/temp2) + str[index:]
					} else {
						str = str[:posFirstSign+1] + strconv.Itoa(temp1%temp2) + str[index:]
					}
					break
				} else if index == size-1 && posSecondSign != -1 {
					var temp1, temp2 int
					temp1, err := strconv.Atoi(str[posFirstSign+1 : posSecondSign])
					if err != nil {
						panic(err)
					}
					temp2, err = strconv.Atoi(str[posSecondSign+1:])
					if err != nil {
						panic(err)
					}
					if str[posSecondSign] == '*' {
						str = str[:posFirstSign+1] + strconv.Itoa(temp1*temp2)
					} else if str[posSecondSign] == '/' {
						str = str[:posFirstSign+1] + strconv.Itoa(temp1/temp2)
					} else {
						str = str[:posFirstSign+1] + strconv.Itoa(temp1%temp2)
					}
					break
				}
			}
			if posSecondSign == -1 {
				check3 = true
			}
		} else if !check4 { // Приоритет 4: + и -
			size := SizeForString(str)
			firstMinus := 1
			posFirstSign = -1
			for index, char := range str {
				if (char == '+' || char == '-') && posFirstSign == -1 {
					if index == 0 && char == '-' {
						firstMinus = -1
						continue
					}
					posFirstSign = index
				} else if char == '+' || char == '-' {
					var temp1, temp2 int
					temp1, err := strconv.Atoi(str[:posFirstSign])
					if err != nil {
						panic(err)
					}
					temp2, err = strconv.Atoi(str[posFirstSign+1 : index])
					if err != nil {
						panic(err)
					}
					if str[posFirstSign] == '+' {
						str = strconv.Itoa(firstMinus*temp1+temp2) + str[index:]
					} else {
						str = strconv.Itoa(firstMinus*temp1-temp2) + str[index:]
					}
					break
				} else if index == size-1 && posFirstSign != -1 {
					var temp1, temp2 int
					temp1, err := strconv.Atoi(str[:posFirstSign])
					if err != nil {
						panic(err)
					}
					temp2, err = strconv.Atoi(str[posFirstSign+1:])
					if err != nil {
						panic(err)
					}
					if str[posFirstSign] == '+' {
						str = strconv.Itoa(firstMinus*temp1 + temp2)
					} else {
						str = strconv.Itoa(firstMinus*temp1 - temp2)
					}
					break
				}
			}
			if posFirstSign == -1 {
				check4 = true
			}
		}
	}
}

func main() {
	file, err := os.Create("history.txt")
	if err != nil {
		fmt.Println("Ошибка: ", err)
		return
	}
	historySlice := []string{}
	historySliceAnswer := []int{}
	historyMap := make(map[string]int)
	defer file.Close()
	defer fmt.Println("Golanger 1")
	defer fmt.Println("Golanger 2")
	for {
		fmt.Println("Введите\n1 - Для ввода нового примера\n2 - Для завершения программы")
		var choose int
		var s string
		_, err := fmt.Scan(&choose)
		if err != nil {
			fmt.Println("Ошибка: ", err)
			return
		}
		if choose != 1 {
			if choose == 2 {
				fmt.Println("Программа успешно завершена!!!")
				break
			}
			fmt.Println("Ошибка: Неверный выбор!!!")
			continue
		}
		fmt.Print("Введите пример:")
		_, err = fmt.Scan(&s)
		if err != nil {
			fmt.Println("Ошибка: ", err)
			return
		}
		str := s
		checker := true // Есть ли скобки
		for checker {
			checker = false
			indexFirst := -1  // Скобка (
			indexSecond := -1 // Скобка )
			for index, char := range s {
				if char == '(' {
					checker = true
					indexFirst = index
				} else if char == ')' && indexFirst != -1 {
					indexSecond = index
					s = s[:indexFirst] + Calculate(s[indexFirst+1:indexSecond]) + s[indexSecond+1:]
					break
				}
			}
		}
		if CheckSigns(s) {
			s = Calculate(s)
		}
		fmt.Println(s)
		historyMap[str], err = strconv.Atoi(s)
		if err != nil {
			fmt.Println("Ошибка: ", err)
			return
		}
		historySlice = append(historySlice, str)
		historySliceAnswer = append(historySliceAnswer, historyMap[str])
		file.Write([]byte(str + " = " + strconv.Itoa(historyMap[str]) + "\n"))
	}
	fmt.Println("История в мапе: ", historyMap)
	fmt.Println("История в массивах(слайсах):\nПримеры: ", historySlice, "\nОтветы: ", historySliceAnswer)
	return
}
