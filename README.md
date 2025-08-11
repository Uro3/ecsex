# ecsex

A CLI tool for executing commands in AWS ECS containers interactively.

## Prerequisites

- AWS CLI configured with appropriate permissions
- AWS ECS Execute Command feature enabled on your ECS tasks
- Go 1.24 or later

## Installation

```bash
go install github.com/Uro3/ecsex/cmd/ecsex@latest
```

Or clone and build:

```bash
git clone https://github.com/Uro3/ecsex.git
cd ecsex
go build -o ecsex cmd/ecsex/main.go
```

## Usage

Run the tool and follow the interactive prompts:

```bash
ecsex
```

## Required AWS Permissions

Your AWS credentials need the following permissions:

```json
{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Action": [
                "ecs:ListClusters",
                "ecs:ListServices",
                "ecs:ListTasks",
                "ecs:DescribeTasks",
                "ecs:ExecuteCommand"
            ],
            "Resource": "*"
        }
    ]
}
```

## ECS Execute Command Setup

Ensure that your ECS tasks have the Execute Command feature enabled.

For more detailed information, please refer to the [AWS documentation](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/ecs-exec.html).
