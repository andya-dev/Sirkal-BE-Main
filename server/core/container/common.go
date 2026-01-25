package container

func (c *Container) Close() {
	if c.DB != nil {
		_ = c.DB.Close()
	}

	if c.Redis != nil {
		_ = c.Redis.Close()
	}

	if c.Zap != nil {
		_ = c.Zap.Sync()
	}
}
