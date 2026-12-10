package core

import (
	"github.com/sagernet/sing-box/option"
)

func (c *Core) ValidateInbound(config []byte) error {
	var inboundConfig option.Inbound
	return inboundConfig.UnmarshalJSONContext(c.GetCtx(), config)
}

func (c *Core) ValidateOutbound(config []byte) error {
	var outboundConfig option.Outbound
	return outboundConfig.UnmarshalJSONContext(c.GetCtx(), config)
}

func (c *Core) ValidateEndpoint(config []byte) error {
	var endpointConfig option.Endpoint
	return endpointConfig.UnmarshalJSONContext(c.GetCtx(), config)
}

func (c *Core) ValidateService(config []byte) error {
	var srvConfig option.Service
	return srvConfig.UnmarshalJSONContext(c.GetCtx(), config)
}

func (c *Core) ValidateConfig(config []byte) error {
	var opt option.Options
	return opt.UnmarshalJSONContext(c.GetCtx(), config)
}
