package command

type History struct {
	StandardIO
}

func (h *History) Execute() error {
	h.ensureDefaults()

	return nil
}

func (h *History) GetType() string {
	return "history is a shell builtin"
}
