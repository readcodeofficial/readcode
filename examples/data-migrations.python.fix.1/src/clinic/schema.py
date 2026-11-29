MIGRATIONS = {
    "1_create_patients": """
        CREATE TABLE patients (id INTEGER PRIMARY KEY, name TEXT NOT NULL);
    """,
    "2_create_appointments": """
        CREATE TABLE appointments (
            id INTEGER PRIMARY KEY,
            patient_id INTEGER NOT NULL REFERENCES patients(id),
            starts_at TEXT NOT NULL,
            status TEXT NOT NULL DEFAULT 'booked'
        );
    """,
    "3_add_patient_phone": """
        ALTER TABLE patients ADD COLUMN phone TEXT;
    """,
    "4_create_doctors": """
        CREATE TABLE doctors (id INTEGER PRIMARY KEY, name TEXT NOT NULL, specialty TEXT);
        INSERT INTO doctors (name, specialty) VALUES ('Dr. Osei', 'general');
    """,
    "5_add_appointment_doctor": """
        ALTER TABLE appointments ADD COLUMN doctor_id INTEGER REFERENCES doctors(id);
    """,
    "6_add_patient_email": """
        ALTER TABLE patients ADD COLUMN email TEXT;
    """,
    "7_add_appointment_notes": """
        ALTER TABLE appointments ADD COLUMN notes TEXT NOT NULL DEFAULT '';
    """,
    "8_index_appointments_by_patient": """
        CREATE INDEX idx_appt_patient ON appointments (patient_id, starts_at);
    """,
    "9_add_doctor_room": """
        ALTER TABLE doctors ADD COLUMN room TEXT;
    """,
    "10_index_appointments_by_doctor": """
        CREATE INDEX idx_appt_doctor ON appointments (doctor_id, starts_at);
    """,
    "11_index_patients_by_phone": """
        CREATE INDEX idx_patient_phone ON patients (phone);
    """,
}
