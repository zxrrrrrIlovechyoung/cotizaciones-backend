package domain

import "errors"

// Errores de negocio. Cualquier capa externa (handlers, usecase) los reconoce
// con errors.Is, sin acoplarse a errores específicos de pgx o de Fiber.
var (
	ErrUserNotFound               = errors.New("usuario no encontrado")
	ErrInvalidCredentials         = errors.New("credenciales inválidas")
	ErrContrasenaActualIncorrecta = errors.New("la contraseña actual es incorrecta")
	ErrContrasenaInvalida         = errors.New("Usa de 8 a 20 caracteres, con mayúscula, minúscula, número y carácter especial. Máximo 72 bytes")
	ErrContrasenaSinCambios       = errors.New("La nueva contraseña debe ser distinta de la actual")

	ErrClienteNotFound        = errors.New("cliente no encontrado")
	ErrClienteInvalido        = errors.New("datos de cliente inválidos")
	ErrClienteConCotizaciones = errors.New("el cliente tiene cotizaciones asociadas y no puede eliminarse")

	ErrCotizacionNotFound  = errors.New("cotización no encontrada")
	ErrCotizacionInvalida  = errors.New("datos de cotización inválidos")
	ErrCotizacionArchivada = errors.New("La cotización está archivada y disponible solo para consulta.")
)
