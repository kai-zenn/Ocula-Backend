DROP TRIGGER IF EXISTS calibration_account_role_check ON calibration_sessions;
DROP TRIGGER IF EXISTS learner_accessibility_account_role_check ON learner_accessibility_settings;
DROP FUNCTION IF EXISTS validate_calibration_accounts();
DROP FUNCTION IF EXISTS validate_learner_accessibility_account();
DROP FUNCTION IF EXISTS validate_student_account(uuid);

DROP TABLE IF EXISTS auth_sessions;
DROP TABLE IF EXISTS calibration_sessions;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS learner_accessibility_settings;
