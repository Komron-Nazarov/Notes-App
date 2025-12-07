package notes

import (
    "encoding/json"
    "net/http"
    "strconv"
    "strings"
)



func HandleNotesCRUD(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    path := r.URL.Path

    if path == "/notes" {
        switch r.Method {
        case http.MethodGet:
            HandleGetAll(w, r)

        case http.MethodPost:
            HandleCreate(w, r)

        default:
            http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
        }
        return
    }

    if strings.HasPrefix(path, "/notes/") {
        id := strings.TrimPrefix(path, "/notes/")
        if id == "" {
            http.Error(w, "ID отсутствует", http.StatusBadRequest)
            return
        }

        switch r.Method {
        case http.MethodGet:
            HandleGetByID(w, r, id)

        case http.MethodPut:
            HandleUpdate(w, r, id)

        case http.MethodPatch:
            HandlePatch(w, r, id)

        case http.MethodDelete:
            HandleDelete(w, r, id)

        default:
            http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
        }

        return
    }

    http.NotFound(w, r)
}



func HandleGetAll(w http.ResponseWriter, r *http.Request) {
    notes, err := GetAllNotes()
    if err != nil {
        http.Error(w, "Ошибка получения", http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(notes)
}



func HandleCreate(w http.ResponseWriter, r *http.Request) {
    var n Note

    if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
        http.Error(w, "Неверный JSON", http.StatusBadRequest)
        return
    }

    if err := CreateNote(&n); err != nil {
        http.Error(w, "Ошибка создания", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(n)
}



func HandleGetByID(w http.ResponseWriter, r *http.Request, id string) {
    note, err := GetNoteByID(id)
    if err != nil {
        http.Error(w, "Не найдено", http.StatusNotFound)
        return
    }

    json.NewEncoder(w).Encode(note)
}



func HandleUpdate(w http.ResponseWriter, r *http.Request, id string) {
    var n Note

    if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
        http.Error(w, "Неверный JSON", http.StatusBadRequest)
        return
    }

    num, _ := strconv.Atoi(id)
    n.ID = num

    if err := UpdateNoteInDB(&n); err != nil {
        http.Error(w, "Ошибка обновления", http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(n)
}



func HandlePatch(w http.ResponseWriter, r *http.Request, id string) {
    var n Note

    if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
        http.Error(w, "Неверный JSON", http.StatusBadRequest)
        return
    }

    num, _ := strconv.Atoi(id)
    n.ID = num

    if err := UpdateNoteInDB(&n); err != nil {
        http.Error(w, "Ошибка PATCH", http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(n)
}



func HandleDelete(w http.ResponseWriter, r *http.Request, id string) {
    if err := DeleteNoteInDB(id); err != nil {
        http.Error(w, "Ошибка удаления", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}
