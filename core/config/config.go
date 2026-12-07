package config

type Config struct {
	VRE struct {
		LibraryPath string
		HMACSecret  string
	}
	Skills struct {
		Paths []string
	}
	Tools struct {
		TimeoutSeconds int
	}
	Compression struct {
		Enabled bool
		Threshold float64
	}
}

func Load() *Config {
	return &Config{
		VRE: struct {
			LibraryPath string
			HMACSecret  string
		}{
			LibraryPath: "../vre/target/release/libvre.so",
			HMACSecret:  "dev-secret-change-in-production",
		},
	}
}