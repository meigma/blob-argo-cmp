package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/meigma/blob"
)

// CacheOptions returns blob client options for the configured cache.
// Returns nil if caching is disabled.
func (c *PolicyConfig) CacheOptions() ([]blob.Option, error) {
	if c.Cache == nil || !c.Cache.Enabled {
		return nil, nil
	}

	var opts []blob.Option
	opts = append(opts, blob.WithCacheDir(c.Cache.Directory))

	if c.Cache.RefTTL != "" {
		ttl, err := time.ParseDuration(c.Cache.RefTTL)
		if err != nil {
			return nil, fmt.Errorf("invalid cache.refTTL: %w", err)
		}
		opts = append(opts, blob.WithRefCacheTTL(ttl))
	}

	return opts, nil
}

// validateCache validates cache configuration.
func validateCache(cache *CacheConfig) error {
	if cache == nil || !cache.Enabled {
		return nil
	}
	if cache.Directory == "" {
		return errors.New("cache.directory is required when caching is enabled")
	}
	if cache.RefTTL != "" {
		if _, err := time.ParseDuration(cache.RefTTL); err != nil {
			return fmt.Errorf("cache.refTTL: invalid duration: %w", err)
		}
	}
	return nil
}
