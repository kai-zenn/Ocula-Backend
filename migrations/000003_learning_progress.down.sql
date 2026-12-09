DROP TRIGGER IF EXISTS quiz_answer_consistency_check ON quiz_attempt_answers;
DROP FUNCTION IF EXISTS validate_quiz_answer_consistency();
DROP TRIGGER IF EXISTS quiz_attempts_space_check ON quiz_attempts;
DROP FUNCTION IF EXISTS validate_quiz_attempt_space();
DROP TRIGGER IF EXISTS material_progress_space_check ON material_progress;
DROP FUNCTION IF EXISTS validate_material_progress_space();
DROP TABLE IF EXISTS quiz_attempt_answers;
DROP TABLE IF EXISTS quiz_attempts;
DROP TABLE IF EXISTS material_progress;
