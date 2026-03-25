provider "oci" {}

resource "oci_core_instance" "generated_oci_core_instance" {
	agent_config {
		is_management_disabled = "false"
		is_monitoring_disabled = "false"
		plugins_config {
			desired_state = "DISABLED"
			name = "WebLogic Management Service"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "Vulnerability Scanning"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "Oracle Java Management Service"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "OS Management Hub Agent"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "Management Agent"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "Fleet Application Management Service"
		}
		plugins_config {
			desired_state = "ENABLED"
			name = "Custom Logs Monitoring"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "Compute RDMA GPU Monitoring"
		}
		plugins_config {
			desired_state = "ENABLED"
			name = "Compute Instance Run Command"
		}
		plugins_config {
			desired_state = "ENABLED"
			name = "Compute Instance Monitoring"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "Compute HPC RDMA Auto-Configuration"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "Compute HPC RDMA Authentication"
		}
		plugins_config {
			desired_state = "ENABLED"
			name = "Cloud Guard Workload Protection"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "Block Volume Management"
		}
		plugins_config {
			desired_state = "DISABLED"
			name = "Bastion"
		}
	}
	availability_config {
		recovery_action = "RESTORE_INSTANCE"
	}
	availability_domain = "pwEY:US-CHICAGO-1-AD-3"
	compartment_id = "ocid1.tenancy.oc1..aaaaaaaa537w62i4ciikj4qtm2k5p5ifhoz2b7rorzlplgzlvwde7q3uxtcq"
	create_vnic_details {
		assign_ipv6ip = "false"
		assign_private_dns_record = "true"
		assign_public_ip = "true"
		subnet_id = "${oci_core_subnet.generated_oci_core_subnet.id}"
	}
	display_name = "instance-20260324-2032"
	instance_options {
		are_legacy_imds_endpoints_disabled = "false"
	}
	is_pv_encryption_in_transit_enabled = "true"
	metadata = {
		"ssh_authorized_keys" = "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQCvm1uUIPqZKohWom86XdSKPLap6wIZTGM5qY9AINjZT9iEG8VCzYee1IWmDbv3NG5aFSc5DjHKaBuS6sjvVb1ZMWUc/lNIqG6E89c4SrOuSJOikoQh7PTt0qzeoCZ+JUliT8HOm0WJ/qDzgMYxxloKJAubTxZuNRhnx4DotOwc9+ShZq1H/GYp/WfohH2EUQHcRHX2nEXSSB7Q6YRI62IzJbfK445fl0Bw6ftgwBP3VHguG4NcJmEuRyUZ6rcZsa3erhQR9Evj1G6hDEYwCjOez/cJsgJToJz7tYqRLKk782S983A1fFcVmCrlydSlqfA6J9rpDsRvhJAsQY6GfXfZ ssh-key-2026-03-25"
	}
	shape = "VM.Standard.A1.Flex"
	shape_config {
		memory_in_gbs = "6"
		ocpus = "1"
	}
	source_details {
		source_id = "ocid1.image.oc1.us-chicago-1.aaaaaaaaz52aooqrhseva4rpgnekwfenqzdwagfto4ithkvy4mbysuatc22q"
		source_type = "image"
	}
}

resource "oci_core_vcn" "generated_oci_core_vcn" {
	cidr_block = "10.0.0.0/16"
	compartment_id = "ocid1.tenancy.oc1..aaaaaaaa537w62i4ciikj4qtm2k5p5ifhoz2b7rorzlplgzlvwde7q3uxtcq"
	display_name = "vcn-20260324-2101"
	dns_label = "vcn03242103"
}

resource "oci_core_subnet" "generated_oci_core_subnet" {
	cidr_block = "10.0.0.0/24"
	compartment_id = "ocid1.tenancy.oc1..aaaaaaaa537w62i4ciikj4qtm2k5p5ifhoz2b7rorzlplgzlvwde7q3uxtcq"
	display_name = "subnet-20260324-2058"
	dns_label = "subnet03242103"
	route_table_id = "${oci_core_vcn.generated_oci_core_vcn.default_route_table_id}"
	vcn_id = "${oci_core_vcn.generated_oci_core_vcn.id}"
}

resource "oci_core_internet_gateway" "generated_oci_core_internet_gateway" {
	compartment_id = "ocid1.tenancy.oc1..aaaaaaaa537w62i4ciikj4qtm2k5p5ifhoz2b7rorzlplgzlvwde7q3uxtcq"
	display_name = "Internet Gateway vcn-20260324-2101"
	enabled = "true"
	vcn_id = "${oci_core_vcn.generated_oci_core_vcn.id}"
}

resource "oci_core_default_route_table" "generated_oci_core_default_route_table" {
	route_rules {
		destination = "0.0.0.0/0"
		destination_type = "CIDR_BLOCK"
		network_entity_id = "${oci_core_internet_gateway.generated_oci_core_internet_gateway.id}"
	}
	manage_default_resource_id = "${oci_core_vcn.generated_oci_core_vcn.default_route_table_id}"
}
