package platform

func ExportsDir() (string, error) {
	return SubDir("exports")
}

func (ExportSink) OpenDir() error {
	dir, err := ExportsDir()
	if err != nil {
		return err
	}
	return openWithSystem(dir)
}
