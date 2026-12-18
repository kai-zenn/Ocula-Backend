package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ocula-backend/internal/delivery/http/middleware"
	reqdto "ocula-backend/internal/dto/request"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/response"
	"ocula-backend/internal/usecase"
)

// QuizHandler menangani HTTP request untuk endpoint kuis guru maupun siswa.
type QuizHandler struct {
	quiz usecase.IQuizUsecase
}

// NewQuizHandler membuat instance baru QuizHandler.
func NewQuizHandler(quiz usecase.IQuizUsecase) *QuizHandler {
	return &QuizHandler{quiz: quiz}
}

// TEACHER — QUIZ ENDPOINTS
// CreateQuiz menangani POST /teacher/topics/:topicId/quizzes untuk membuat kuis baru.
func (h *QuizHandler) CreateQuiz(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	topicID, ok := parseUUIDParam(c, "topicId")
	if !ok {
		return
	}

	var req reqdto.CreateQuizRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.CreateQuiz(c.Request.Context(), principal, topicID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// ListTeacherQuizzes menangani GET /teacher/topics/:topicId/quizzes untuk melihat semua kuis di topik.
func (h *QuizHandler) ListTeacherQuizzes(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	topicID, ok := parseUUIDParam(c, "topicId")
	if !ok {
		return
	}

	result, err := h.quiz.ListTeacherQuizzes(c.Request.Context(), principal, topicID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// GetTeacherQuiz menangani GET /teacher/quizzes/:quizId untuk melihat detail kuis dan daftar versinya.
func (h *QuizHandler) GetTeacherQuiz(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	quizID, ok := parseUUIDParam(c, "quizId")
	if !ok {
		return
	}

	result, err := h.quiz.GetTeacherQuiz(c.Request.Context(), principal, quizID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// UpdateQuiz menangani PATCH /teacher/quizzes/:quizId untuk mengubah judul, deskripsi, atau status kuis.
func (h *QuizHandler) UpdateQuiz(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	quizID, ok := parseUUIDParam(c, "quizId")
	if !ok {
		return
	}

	var req reqdto.UpdateQuizRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.UpdateQuiz(c.Request.Context(), principal, quizID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// TEACHER — QUIZ VERSION ENDPOINTS
// CreateQuizVersion menangani POST /teacher/quizzes/:quizId/versions untuk membuat draf versi baru.
func (h *QuizHandler) CreateQuizVersion(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	quizID, ok := parseUUIDParam(c, "quizId")
	if !ok {
		return
	}

	var req reqdto.CreateQuizVersionRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.CreateQuizVersion(c.Request.Context(), principal, quizID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// GetTeacherQuizVersion menangani GET /teacher/quiz-versions/:versionId untuk melihat soal & kunci jawaban versi kuis.
func (h *QuizHandler) GetTeacherQuizVersion(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	versionID, ok := parseUUIDParam(c, "versionId")
	if !ok {
		return
	}

	result, err := h.quiz.GetTeacherQuizVersion(c.Request.Context(), principal, versionID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// UpdateQuizVersion menangani PATCH /teacher/quiz-versions/:versionId untuk mengedit versi DRAFT.
func (h *QuizHandler) UpdateQuizVersion(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	versionID, ok := parseUUIDParam(c, "versionId")
	if !ok {
		return
	}

	var req reqdto.UpdateQuizVersionRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.UpdateQuizVersion(c.Request.Context(), principal, versionID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// PublishQuizVersion menangani POST /teacher/quiz-versions/:versionId/publish untuk menerbitkan versi DRAFT.
func (h *QuizHandler) PublishQuizVersion(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	versionID, ok := parseUUIDParam(c, "versionId")
	if !ok {
		return
	}

	result, err := h.quiz.PublishQuizVersion(c.Request.Context(), principal, versionID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// TEACHER — QUESTION & OPTION ENDPOINTS
// CreateQuestion menangani POST /teacher/quiz-versions/:versionId/questions untuk menambah soal ke versi DRAFT.
func (h *QuizHandler) CreateQuestion(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	versionID, ok := parseUUIDParam(c, "versionId")
	if !ok {
		return
	}

	var req reqdto.CreateQuizQuestionRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.CreateQuestion(c.Request.Context(), principal, versionID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// UpdateQuestion menangani PATCH /teacher/quiz-questions/:questionId untuk mengedit soal pada versi DRAFT.
func (h *QuizHandler) UpdateQuestion(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	questionID, ok := parseUUIDParam(c, "questionId")
	if !ok {
		return
	}

	var req reqdto.UpdateQuizQuestionRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.UpdateQuestion(c.Request.Context(), principal, questionID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// DeleteQuestion menangani DELETE /teacher/quiz-questions/:questionId untuk menghapus soal pada versi DRAFT.
func (h *QuizHandler) DeleteQuestion(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	questionID, ok := parseUUIDParam(c, "questionId")
	if !ok {
		return
	}

	if err := h.quiz.DeleteQuestion(c.Request.Context(), principal, questionID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// CreateOption menangani POST /teacher/quiz-questions/:questionId/options untuk menambah pilihan jawaban.
func (h *QuizHandler) CreateOption(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	questionID, ok := parseUUIDParam(c, "questionId")
	if !ok {
		return
	}

	var req reqdto.CreateAnswerOptionRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.CreateOption(c.Request.Context(), principal, questionID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// UpdateOption menangani PATCH /teacher/quiz-options/:optionId untuk memperbarui pilihan jawaban.
func (h *QuizHandler) UpdateOption(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	optionID, ok := parseUUIDParam(c, "optionId")
	if !ok {
		return
	}

	var req reqdto.UpdateAnswerOptionRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.UpdateOption(c.Request.Context(), principal, optionID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// DeleteOption menangani DELETE /teacher/quiz-options/:optionId untuk menghapus pilihan jawaban.
func (h *QuizHandler) DeleteOption(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	optionID, ok := parseUUIDParam(c, "optionId")
	if !ok {
		return
	}

	if err := h.quiz.DeleteOption(c.Request.Context(), principal, optionID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// STUDENT — QUIZ & ATTEMPT ENDPOINTS
// ListStudentQuizzes menangani GET /student/topics/:topicId/quizzes untuk daftar kuis tersedia bagi siswa.
func (h *QuizHandler) ListStudentQuizzes(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	topicID, ok := parseUUIDParam(c, "topicId")
	if !ok {
		return
	}

	result, err := h.quiz.ListStudentQuizzes(c.Request.Context(), principal, topicID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// GetStudentQuizVersion menangani GET /student/quizzes/:quizId untuk memuat soal versi PUBLISHED tanpa kunci jawaban.
func (h *QuizHandler) GetStudentQuizVersion(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	quizID, ok := parseUUIDParam(c, "quizId")
	if !ok {
		return
	}

	result, err := h.quiz.GetStudentQuizVersion(c.Request.Context(), principal, quizID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// StartQuizAttempt menangani POST /student/enrollments/:enrollmentId/quiz-attempts untuk memulai percobaan kuis.
func (h *QuizHandler) StartQuizAttempt(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	var req reqdto.StartQuizAttemptRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.StartQuizAttempt(c.Request.Context(), principal, enrollmentID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// SubmitQuizAttempt menangani POST /student/enrollments/:enrollmentId/quiz-attempts/:attemptId/submit untuk mengirim jawaban dan menghitung nilai.
func (h *QuizHandler) SubmitQuizAttempt(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	attemptID, ok := parseUUIDParam(c, "attemptId")
	if !ok {
		return
	}

	var req reqdto.SubmitQuizAttemptRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.quiz.SubmitQuizAttempt(c.Request.Context(), principal, enrollmentID, attemptID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// ListStudentQuizAttempts menangani GET /student/enrollments/:enrollmentId/quiz-attempts untuk riwayat attempt siswa.
func (h *QuizHandler) ListStudentQuizAttempts(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	result, err := h.quiz.ListStudentQuizAttempts(c.Request.Context(), principal, enrollmentID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// GetStudentQuizAttempt menangani GET /student/enrollments/:enrollmentId/quiz-attempts/:attemptId untuk detail hasil attempt siswa.
func (h *QuizHandler) GetStudentQuizAttempt(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	attemptID, ok := parseUUIDParam(c, "attemptId")
	if !ok {
		return
	}

	result, err := h.quiz.GetStudentQuizAttempt(c.Request.Context(), principal, enrollmentID, attemptID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}
