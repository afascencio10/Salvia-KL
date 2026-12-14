package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTerritorioDeOtra(t *testing.T) {
	nacional, err := territorioDeOtra("__nacional__", "", "05001000", "")
	assert.NoError(t, err)
	assert.Equal(t, "", nacional)

	departamental, err := territorioDeOtra("5", "__departamental__", "", "5")
	assert.NoError(t, err)
	assert.Equal(t, "05000000", departamental)

	departamental, err = territorioDeOtra("5", "__departamental__", "", "05")
	assert.NoError(t, err)
	assert.Equal(t, "05000000", departamental)

	_, err = territorioDeOtra("5", "__departamental__", "", "")
	assert.Error(t, err)

	municipal, err := territorioDeOtra("5", "05001", " 05001000 ", "")
	assert.NoError(t, err)
	assert.Equal(t, "05001000", municipal)

	_, err = territorioDeOtra("5", "05001", " ", "")
	assert.Error(t, err)
}

func TestIcodeSedeOtraCabeEn36(t *testing.T) {
	code := icodeSedeOtra("generica-salud", "05000000", "IPS del norte")
	assert.LessOrEqual(t, len(code), 36)
	assert.Equal(t, code, icodeSedeOtra("generica-salud", "05000000", "  IPS   del norte "))
	assert.NotEqual(t, code, icodeSedeOtra("generica-justicia", "05000000", "IPS del norte"))
}
