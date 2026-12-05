variable "project_id" {
  type        = string
  description = "GCP project to create the test VPC in."
}

variable "region" {
  type        = string
  description = "GCP region for the provider."
}

variable "name" {
  type        = string
  description = "Name prefix for the VPC."
}

variable "routing_mode" {
  type        = string
  default     = "REGIONAL"
  description = "Network-wide routing mode: REGIONAL or GLOBAL."
}

variable "mtu" {
  type        = number
  default     = 1460
  description = "Maximum Transmission Unit in bytes (1460-1500)."
}
