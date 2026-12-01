package client

// readLoop dispatches every line from the server until the connection ends.
func (c *Client) readLoop()

// deliver gives res to the oldest command waiting for a response.
func (c *Client) deliver(res result)

// shutdown marks the client closed and fails every command still waiting.
func (c *Client) shutdown(err error)
