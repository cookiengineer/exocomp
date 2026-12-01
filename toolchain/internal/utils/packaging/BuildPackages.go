package packaging

func BuildPackages(base_dir string, version string, release int, arch string, output_dir string) error {

	packager, err0 := NewPackager(base_dir, version, release, arch, output_dir)

	if err0 == nil {
		return packager.Build()
	} else {
		return err0
	}

}
