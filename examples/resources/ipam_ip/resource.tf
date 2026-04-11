resource "ipam_network" "example" {
  first_ip = "10.0.1.1"
  last_ip  = "10.0.1.254"
}

resource "ipam_ip" "node1" {
  network_id = ipam_network.example.id
  host       = "node-1"
}

resource "ipam_ip" "node2" {
  network_id = ipam_network.example.id
  host       = "node-2"
}
