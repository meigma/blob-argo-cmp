package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateCache(t *testing.T) {
	tests := []struct {
		name    string
		cache   *CacheConfig
		wantErr string
	}{
		{
			name:  "nil cache",
			cache: nil,
		},
		{
			name:  "disabled cache",
			cache: &CacheConfig{Enabled: false},
		},
		{
			name: "enabled with directory",
			cache: &CacheConfig{
				Enabled:   true,
				Directory: "/tmp/cache",
			},
		},
		{
			name: "enabled with directory and refTTL",
			cache: &CacheConfig{
				Enabled:   true,
				Directory: "/tmp/cache",
				RefTTL:    "10m",
			},
		},
		{
			name: "enabled without directory",
			cache: &CacheConfig{
				Enabled: true,
			},
			wantErr: "cache.directory is required",
		},
		{
			name: "invalid refTTL",
			cache: &CacheConfig{
				Enabled:   true,
				Directory: "/tmp/cache",
				RefTTL:    "invalid",
			},
			wantErr: "cache.refTTL: invalid duration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCache(tt.cache)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestParseCacheConfig(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    *CacheConfig
		wantErr string
	}{
		{
			name:  "no cache section",
			input: `apiVersion: blob-cmp.meigma.io/v1alpha1`,
			want:  nil,
		},
		{
			name: "simple cache config",
			input: `
cache:
  enabled: true
  directory: /tmp/blob-cache
`,
			want: &CacheConfig{
				Enabled:   true,
				Directory: "/tmp/blob-cache",
			},
		},
		{
			name: "cache with refTTL",
			input: `
cache:
  enabled: true
  directory: /tmp/blob-cache
  refTTL: 15m
`,
			want: &CacheConfig{
				Enabled:   true,
				Directory: "/tmp/blob-cache",
				RefTTL:    "15m",
			},
		},
		{
			name: "disabled cache explicit",
			input: `
cache:
  enabled: false
  directory: /tmp/blob-cache
`,
			want: &CacheConfig{
				Enabled:   false,
				Directory: "/tmp/blob-cache",
			},
		},
		{
			name: "enabled without directory fails validation",
			input: `
cache:
  enabled: true
`,
			wantErr: "cache.directory is required",
		},
		{
			name: "invalid refTTL fails validation",
			input: `
cache:
  enabled: true
  directory: /tmp/cache
  refTTL: not-a-duration
`,
			wantErr: "cache.refTTL: invalid duration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Parse([]byte(tt.input))
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, cfg)
			if tt.want == nil {
				assert.Nil(t, cfg.Cache)
			} else {
				require.NotNil(t, cfg.Cache)
				assert.Equal(t, tt.want.Enabled, cfg.Cache.Enabled)
				assert.Equal(t, tt.want.Directory, cfg.Cache.Directory)
				assert.Equal(t, tt.want.RefTTL, cfg.Cache.RefTTL)
			}
		})
	}
}

func TestCacheOptions(t *testing.T) {
	t.Run("nil cache returns nil options", func(t *testing.T) {
		cfg := &PolicyConfig{}
		opts, err := cfg.CacheOptions()
		require.NoError(t, err)
		assert.Nil(t, opts)
	})

	t.Run("disabled cache returns nil options", func(t *testing.T) {
		cfg := &PolicyConfig{
			Cache: &CacheConfig{Enabled: false},
		}
		opts, err := cfg.CacheOptions()
		require.NoError(t, err)
		assert.Nil(t, opts)
	})

	t.Run("enabled cache returns options", func(t *testing.T) {
		cfg := &PolicyConfig{
			Cache: &CacheConfig{
				Enabled:   true,
				Directory: "/tmp/cache",
			},
		}
		opts, err := cfg.CacheOptions()
		require.NoError(t, err)
		require.NotNil(t, opts)
		assert.Len(t, opts, 1) // WithCacheDir
	})

	t.Run("cache with refTTL returns two options", func(t *testing.T) {
		cfg := &PolicyConfig{
			Cache: &CacheConfig{
				Enabled:   true,
				Directory: "/tmp/cache",
				RefTTL:    "10m",
			},
		}
		opts, err := cfg.CacheOptions()
		require.NoError(t, err)
		require.NotNil(t, opts)
		assert.Len(t, opts, 2) // WithCacheDir + WithRefCacheTTL
	})

	t.Run("invalid refTTL returns error", func(t *testing.T) {
		cfg := &PolicyConfig{
			Cache: &CacheConfig{
				Enabled:   true,
				Directory: "/tmp/cache",
				RefTTL:    "invalid",
			},
		}
		opts, err := cfg.CacheOptions()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid cache.refTTL")
		assert.Nil(t, opts)
	})
}
