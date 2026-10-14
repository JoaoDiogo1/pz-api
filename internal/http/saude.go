package http

import "net/http"

// Saude responde se a API está de pé, sem login e sem nenhum dado. Quem usa é a
// Lambda de segurança: se, com a máquina ligada, esta rota não responde, a API
// caiu e o vigia de ociosidade não está cuidando do servidor.
func (h *Handlers) Saude(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	responderJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
