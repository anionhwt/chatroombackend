package util

import (
	"math/rand"
	"strings"
	"time"
)

const alphabet = "abcdefghijklmnopqrstuvwxyz"
const INTbet = "1234567890"
const INTandALPHAbet = "abcdefghijklmnopqrstuvwxyz1234567890"

func init() {
	rand.Seed(time.Now().UnixNano())

}

// RandomInt generate a random int between max and min
func RandomInt(min, max int64) int64 {
	return min + rand.Int63n(max-min+1)

}

// RandomString generate a random string whose length is n
func RandomString(n int) string {
	var sb strings.Builder
	k := len(alphabet)
	for i := 0; i < n; i++ {
		c := alphabet[rand.Intn(k)]
		sb.WriteByte(c)

	}
	return sb.String()
}
func RandomStringofINT(n int) string {
	var sb strings.Builder
	k := len(INTbet)
	for i := 0; i < n; i++ {
		c := INTbet[rand.Intn(k)]
		sb.WriteByte(c)
	}
	return sb.String()
}

func RandomStringofINTandCHAR(n int) string {
	var sb strings.Builder
	k := len(INTandALPHAbet)
	for i := 0; i < n; i++ {
		c := INTandALPHAbet[rand.Intn(k)]
		sb.WriteByte(c)
	}
	return sb.String()
}

// RandomUsername generate a random username for database.
func RandomUsername() string {
	return RandomString(6)
}

// RandomUsernickname generate a random nickname for database
func RandomUsernickname() string {
	return RandomString(7)
}

func RandomEmail() string {
	return RandomString(10)
}

func RandomPhone() string {
	return RandomStringofINT(11)
}

func RandomPassword() string {
	return RandomStringofINTandCHAR(12)

}
func RandomAvatar() string {
	return RandomString(13)
}

func RandomBio() string {
	return RandomString(15)
}
