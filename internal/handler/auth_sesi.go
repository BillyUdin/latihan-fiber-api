package handler

import (
	"time"

	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/auth"
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

// Segarkan menerbitkan token baru dari token yang masih berlaku.
func Segarkan(c fiber.Ctx) error {
	id, ok1 := c.Locals("id_pengguna").(uint)
	peran, ok2 := c.Locals("peran").(string)
	if !ok1 || !ok2 {
		return fiber.NewError(fiber.StatusUnauthorized, "Identitas token tidak lengkap")
	}

	konf := config.Muat()
	token, err := auth.TerbitkanToken(id, peran, konf.JwtSecret, konf.JwtTtlMenit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal menerbitkan token")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Token diperbarui",
		"data": fiber.Map{
			"token": token,
			"tipe":  "Bearer",
		},
	})
}

// Logout memasukkan token yang sedang dipakai ke daftar hitam.
func Logout(c fiber.Ctx) error {
	jti, _ := c.Locals("jti").(string)
	exp, _ := c.Locals("token_exp").(time.Time)

	if jti == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Token tidak memiliki ID, silakan login ulang")
	}

	err := config.DB.Create(&model.TokenHitam{Jti: jti, KedaluwarsaPada: exp}).Error
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Gagal mencabut token")
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Logout berhasil",
	})
}