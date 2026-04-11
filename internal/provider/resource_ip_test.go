package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"ipam": providerserver.NewProtocol6WithError(New("test")()),
}

func TestAccIPResource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "ipam_network" "test" {
  first_ip = "10.0.0.1"
  last_ip  = "10.0.0.10"
}

resource "ipam_ip" "node1" {
  network_id = ipam_network.test.id
  host       = "node-1"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ipam_network.test", "first_ip", "10.0.0.1"),
					resource.TestCheckResourceAttr("ipam_network.test", "last_ip", "10.0.0.10"),
					resource.TestCheckResourceAttr("ipam_network.test", "size", "10"),
					resource.TestCheckResourceAttr("ipam_ip.node1", "host", "node-1"),
					resource.TestCheckResourceAttrSet("ipam_ip.node1", "ip_address"),
				),
			},
		},
	})
}

func TestAccIPResource_multipleAllocations(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "ipam_network" "test" {
  first_ip = "10.0.0.1"
  last_ip  = "10.0.0.10"
}

resource "ipam_ip" "node1" {
  network_id = ipam_network.test.id
  host       = "node-1"
}

resource "ipam_ip" "node2" {
  network_id = ipam_network.test.id
  host       = "node-2"
}

resource "ipam_ip" "node3" {
  network_id = ipam_network.test.id
  host       = "node-3"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("ipam_ip.node1", "ip_address"),
					resource.TestCheckResourceAttrSet("ipam_ip.node2", "ip_address"),
					resource.TestCheckResourceAttrSet("ipam_ip.node3", "ip_address"),
				),
			},
		},
	})
}

func TestAccNetworkResource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "ipam_network" "test" {
  first_ip = "192.168.1.100"
  last_ip  = "192.168.1.200"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ipam_network.test", "first_ip", "192.168.1.100"),
					resource.TestCheckResourceAttr("ipam_network.test", "last_ip", "192.168.1.200"),
					resource.TestCheckResourceAttr("ipam_network.test", "size", "101"),
					resource.TestCheckResourceAttrSet("ipam_network.test", "id"),
				),
			},
		},
	})
}
