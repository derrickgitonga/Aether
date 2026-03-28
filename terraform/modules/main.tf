variable "project_name" {
  type = string
}

variable "region" {
  type = string
}

variable "instance_type" {
  type = string
  default = "t3.micro"
}

provider "aws" {
  region = var.region
}

resource "aws_instance" "aether_instance" {
  ami           = "ami-0c55b159cbfafe1f0" # Placeholder AMI
  instance_type = var.instance_type

  tags = {
    Name = var.project_name
    ManagedBy = "Aether"
  }
}

output "instance_ip" {
  value = aws_instance.aether_instance.public_ip
}
