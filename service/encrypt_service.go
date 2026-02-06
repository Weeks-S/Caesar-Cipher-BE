package service

type Input struct {
	Input string `json:"input"`
	Shift int    `json:"shift"`
}

type EncryptService interface {
	Shift(input Input) string
	Unshift(input Input) string
}
type encryptService struct{}

func NewEncryptService() EncryptService {
	return &encryptService{}
}

func (e *encryptService) Shift(input Input) string {
	res := []rune{}

	for _, char := range input.Input {
		if char <= 'z' && char >= 'a' {
			newChar := ((int(char-'a')+input.Shift)%26 + 26) % 26
			res = append(res, rune(newChar + 'a'))
		} else if char >= 'A' && char <= 'Z' {
			newChar := ((int(char-'A')+input.Shift)%26 + 26) % 26
			res = append(res, rune(newChar + 'A'))
		} else {
			res = append(res, char)
		}
	}

	return string(res)
}


func (e *encryptService) Unshift(input Input) string {
	res := []rune{}

	for _, char := range input.Input {
		if char <= 'z' && char >= 'a' {
			newChar := ((int(char-'a')-input.Shift)%26 + 26) % 26
			res = append(res, rune(newChar + 'a'))
		} else if char >= 'A' && char <= 'Z' {
			newChar := ((int(char-'A')-input.Shift)%26 + 26) % 26
			res = append(res, rune(newChar + 'A'))
		} else {
			res = append(res, char)
		}
	}

	return string(res)
}