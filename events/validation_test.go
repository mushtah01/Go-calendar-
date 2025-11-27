package events

import (
	
	"testing"
	
)


func LongString(str string, multiple int) string {
	result := ""
	for i := 0; i < multiple; i++ {
		result += str
	}
	return result
}

	func TestValidTitle(t *testing.T){
	
	title := "Title, Заголовок"
	if ! isValidTitle(title) {
		t.Errorf("Ожидается допустимый заголовок для %q", title)
	}

	
	title = ""
	if isValidTitle(title) {
		t.Errorf("Ошибка пустого загаловка")
	}

	
	title = LongString("Title", 20)
	if isValidTitle(title) {
		t.Errorf("Загаловок слишеом длинный")
	}
}


	

