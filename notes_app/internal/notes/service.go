package notes

func CreateNote(note *Note) error {
    return CreateNoteInDB(note)
}

func GetAllNotes() ([]Note, error) {
    return GetAllNotesFromDB()
}

func GetNoteByID(id string) (*Note, error) {
    return GetNoteByIDFromDB(id)
}

func UpdateNote(note *Note) error {
    return UpdateNoteInDB(note)
}

func DeleteNote(id string) error {
    return DeleteNoteInDB(id)
}