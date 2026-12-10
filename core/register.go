package core

import (
	"github.com/sagernet/sing-box/adapter/certificate"
	"github.com/sagernet/sing-box/adapter/endpoint"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/adapter/service"
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/include"
)

func InboundRegistry() *inbound.Registry {
	return include.InboundRegistry()
}

func OutboundRegistry() *outbound.Registry {
	return include.OutboundRegistry()
}

func EndpointRegistry() *endpoint.Registry {
	return include.EndpointRegistry()
}

func DNSTransportRegistry() *dns.TransportRegistry {
	return include.DNSTransportRegistry()
}

func ServiceRegistry() *service.Registry {
	return include.ServiceRegistry()
}

func CertificateProviderRegistry() *certificate.Registry {
	return include.CertificateProviderRegistry()
}
