package enums

import (
	"suplier/utils"

	"github.com/gofiber/fiber/v2"
)

var (
	StatusSuccess = &utils.APIStatus{
		Code:    200,
		Message: "Success",
	}

	StatusBadRequest = &utils.APIStatus{
		Code:    400,
		Message: "Bad Request",
		Error:   fiber.ErrBadRequest,
	}
	StatusEmailAlreadyExists = &utils.APIStatus{
		Code:    401,
		Message: "Sudah terdaftar",
		Error:   fiber.ErrBadRequest,
	}
	StatusNikOrKKAlreadyExists = &utils.APIStatus{
		Code:    402,
		Message: "Sudah ada",
		Error:   fiber.ErrBadRequest,
	}
	StatusAdmissionClosed = &utils.APIStatus{
		Code:    403,
		Message: "Tidak Tersedia",
		Error:   fiber.ErrBadRequest,
	}
	StatusRoomOrClassesAlreadyExists = &utils.APIStatus{
		Code:    404,
		Message: "Eror",
		Error:   fiber.ErrBadRequest,
	}
	StatusUserAlreadyExists = &utils.APIStatus{
		Code:    404,
		Message: "Error",
		Error:   fiber.ErrBadRequest,
	}
	StatusAdmissionAlreadyExists = &utils.APIStatus{
		Code:    405,
		Message: "Gagal, silahkan coba lagi",
		Error:   fiber.ErrBadRequest,
	}

	StatusUnauthorized = &utils.APIStatus{
		Code:    4010,
		Message: "Unauthorized",
		Error:   fiber.ErrUnauthorized,
	}
	StatusTokenInvalid = &utils.APIStatus{
		Code:    4011,
		Message: "token tidak valid",
		Error:   fiber.ErrUnauthorized,
	}
	StatusEmailOrPasswordMissMatch = &utils.APIStatus{
		Code:    4012,
		Message: "email atau password tidak cocok",
		Error:   fiber.ErrUnauthorized,
	}
	StatusPasswordMissMatch = &utils.APIStatus{
		Code:    4013,
		Message: "password tidak cocok",
		Error:   fiber.ErrUnauthorized,
	}

	StatusAccessForbidden = &utils.APIStatus{
		Code:    4031,
		Message: "anda tidak berwenang mengakses url ini",
		Error:   fiber.ErrForbidden,
	}
	StatusUserNotValidated = &utils.APIStatus{
		Code:    4034,
		Message: "Pengguna belum melakukan validasi",
		Error:   fiber.ErrForbidden,
	}
	StatusRecordNotFound = &utils.APIStatus{
		Code:    4040,
		Message: "data tidak ditemukan",
		Error:   fiber.ErrNotFound,
	}

	StatusUnprocessableContent = &utils.APIStatus{
		Code:    4220,
		Message: "request body tidak dapat diproses",
		Error:   fiber.ErrUnprocessableEntity,
	}

	StatusInternalServerError = &utils.APIStatus{
		Code:    5000,
		Message: "Sedang terjadi masalah, silakan coba lagi nanti.",
		Error:   fiber.ErrInternalServerError,
	}
)
