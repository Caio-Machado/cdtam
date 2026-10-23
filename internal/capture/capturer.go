package capture

func Run(target CaptureTarget, outs []Output) error {
	screenshot, err := target.Capture()
	if err != nil {
		return err
	}

	for _, out := range outs {
		if err := out.Write(screenshot); err != nil {
			return err
		}
	}
	return nil
}
