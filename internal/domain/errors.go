package domain

type AppError struct {
	Status int
	Code   string
	Msg    string
}

func (e *AppError) Error() string {
	return e.Msg
}

func NotFound(msg string) *AppError { return &AppError{Status: 404, Code: "not_found", Msg: msg} }
func AlreadyExists(msg string) *AppError {
	return &AppError{Status: 409, Code: "already_exists", Msg: msg}
}
func Failed(msg string) *AppError { return &AppError{Status: 500, Code: "failed", Msg: msg} }
func InternalError(msg string) *AppError {
	return &AppError{Status: 500, Code: "internal_error", Msg: msg}
}
func InvalidData(msg string) *AppError { return &AppError{Status: 400, Code: "invalid_data", Msg: msg} }
func InvalidRequest(msg string) *AppError {
	return &AppError{Status: 400, Code: "invalid_request", Msg: msg}
}
func UserNotFound(msg string) *AppError {
	return &AppError{Status: 400, Code: "user_not_found", Msg: msg}
}
func NoReceiverCipherText(msg string) *AppError {
	return &AppError{Status: 400, Code: "no_receiver_cipher_text", Msg: msg}
}
func NoSenderCipherText(msg string) *AppError {
	return &AppError{Status: 400, Code: "no_sender_cipher_text", Msg: msg}
}
func NoSyncKeyCiphertext(msg string) *AppError {
	return &AppError{Status: 400, Code: "no_sync_key_ciphertext", Msg: msg}
}
func NoSyncKeyNonce(msg string) *AppError {
	return &AppError{Status: 400, Code: "no_sync_key_nonce", Msg: msg}
}
func InvalidReceiverCiphertextLength(msg string) *AppError {
	return &AppError{Status: 400, Code: "invalid_receiver_ciphertext_length", Msg: msg}
}
func InvalidSenderCiphertextLength(msg string) *AppError {
	return &AppError{Status: 400, Code: "invalid_sender_ciphertext_length", Msg: msg}
}
func InvalidNonceLength(msg string) *AppError {
	return &AppError{Status: 400, Code: "invalid_nonce_length", Msg: msg}
}
func InvalidSyncKeyLength(msg string) *AppError {
	return &AppError{Status: 400, Code: "invalid_sync_key_length", Msg: msg}
}
func Expired(msg string) *AppError    { return &AppError{Status: 400, Code: "expired", Msg: msg} }
func NotExpired(msg string) *AppError { return &AppError{Status: 400, Code: "not_expired", Msg: msg} }
func Unauthorized(msg string) *AppError {
	return &AppError{Status: 401, Code: "unauthorized", Msg: msg}
}
func UserBlocked(msg string) *AppError {
	return &AppError{Status: 403, Code: "user_blocked", Msg: msg}
}
func Forbidden(msg string) *AppError {
	return &AppError{Status: 403, Code: "forbidden", Msg: msg}
}
func TooManyRequests(msg string) *AppError {
	return &AppError{Status: 429, Code: "too_many_requests", Msg: msg}
}
func FileTooLarge(msg string) *AppError {
	return &AppError{Status: 413, Code: "file_too_large", Msg: msg}
}
func DailyQuotaExceeded(msg string) *AppError {
	return &AppError{Status: 429, Code: "daily_quota_exceeded", Msg: msg}
}
func TotalQuotaExceeded(msg string) *AppError {
	return &AppError{Status: 429, Code: "total_quota_exceeded", Msg: msg}
}
func TooManyPendingUploads(msg string) *AppError {
	return &AppError{Status: 429, Code: "too_many_pending_uploads", Msg: msg}
}
func UploadRateLimited(msg string) *AppError {
	return &AppError{Status: 429, Code: "upload_rate_limited", Msg: msg}
}
func UploadNotFound(msg string) *AppError {
	return &AppError{Status: 404, Code: "upload_not_found", Msg: msg}
}
func UploadExpired(msg string) *AppError {
	return &AppError{Status: 400, Code: "upload_expired", Msg: msg}
}
