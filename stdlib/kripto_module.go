package stdlib

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"

	"github.com/IshikawaUta/IDN-Lang/object"
)

func newKriptoModule() *object.Modul {
	hashFunc := func(name string, fn func([]byte) []byte) object.BuiltinFunction {
		return func(args []object.Value) (object.Value, error) {
			if err := arity(name, args, 1); err != nil {
				return nil, err
			}
			text, err := teksArg(name, args, 0)
			if err != nil {
				return nil, err
			}
			sum := fn([]byte(text))
			return object.Teks(hex.EncodeToString(sum)), nil
		}
	}
	exports := map[string]object.Value{
		"sha256": builtin("sha256", hashFunc("sha256", func(data []byte) []byte {
			sum := sha256.Sum256(data)
			return sum[:]
		})),
		"sha512": builtin("sha512", hashFunc("sha512", func(data []byte) []byte {
			sum := sha512.Sum512(data)
			return sum[:]
		})),
		"acak": builtin("acak", func(args []object.Value) (object.Value, error) {
			if err := arity("acak", args, 1); err != nil {
				return nil, err
			}
			count, err := integerArg("acak", args, 0)
			if err != nil {
				return nil, err
			}
			if count < 0 {
				return nil, errors.New("jumlah byte acak tidak boleh negatif")
			}
			buffer := make([]byte, count)
			if _, err := rand.Read(buffer); err != nil {
				return nil, fmt.Errorf("gagal menghasilkan angka acak aman: %w", err)
			}
			return object.Teks(hex.EncodeToString(buffer)), nil
		}),
		"acak_angka": builtin("acak_angka", func(args []object.Value) (object.Value, error) {
			if err := arity("acak_angka", args, 1); err != nil {
				return nil, err
			}
			limit, err := integerArg("acak_angka", args, 0)
			if err != nil {
				return nil, err
			}
			if limit <= 0 {
				return nil, errors.New("batas acak harus lebih besar dari 0")
			}
			max := big.NewInt(int64(limit))
			number, randErr := rand.Int(rand.Reader, max)
			if randErr != nil {
				return nil, fmt.Errorf("gagal menghasilkan angka acak aman: %w", randErr)
			}
			if !number.IsInt64() {
				return nil, errors.New("angka acak tidak dapat direpresentasikan")
			}
			return object.Angka(float64(number.Int64())), nil
		}),
	}
	return object.NewModul("kripto", exports)
}
