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