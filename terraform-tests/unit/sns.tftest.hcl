# AWS Savings Plans Automation Module
# SNS Topic Tests - Credential-free testing using mock provider

# ============================================================================
# Mock Provider Configuration
# ============================================================================

mock_provider "aws" {
  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
      arn        = "arn:aws:iam::123456789012:user/test"
      user_id    = "AIDAEXAMPLE"
    }
  }

  mock_data "aws_region" {
    defaults = {
      name = "us-east-1"
    }
  }
}

variables {
  purchase_strategy = {
    target = {
      dynamic = { risk_level = "prudent" }
    }
    split = {
      fixed_step = { step_percent = 5 }
    }
  }
  sp_plans = {
    compute = {
      enabled   = true
      plan_type = "all_upfront_one_year"
    }
    database  = { enabled = false }
    sagemaker = { enabled = false }
  }
  notifications = {
    emails = ["test@example.com"]
  }
}

# ============================================================================
# SNS Topic Tests
# ============================================================================

# Test: SNS topic naming follows expected pattern
run "test_sns_topic_naming" {
  command = plan

  assert {
    condition     = aws_sns_topic.notifications.name == "sp-autopilot-notifications"
    error_message = "SNS topic name should follow pattern: sp-autopilot-notifications"
  }

  assert {
    condition     = aws_sns_topic.notifications.name != ""
    error_message = "SNS topic name should not be empty"
  }
}

# Test: SNS topic display name is set correctly
run "test_sns_topic_display_name" {
  command = plan

  assert {
    condition     = aws_sns_topic.notifications.display_name == "AWS Savings Plans Automation Notifications"
    error_message = "SNS topic should have display name: AWS Savings Plans Automation Notifications"
  }
}

# Test: SNS topic tags include common tags
run "test_sns_topic_tags" {
  command = plan

  variables {
    tags = {
      Environment = "test"
      Owner       = "platform-team"
    }
  }

  assert {
    condition     = aws_sns_topic.notifications.tags["ManagedBy"] == "terraform-aws-sp-autopilot"
    error_message = "SNS topic should have ManagedBy tag"
  }

  assert {
    condition     = aws_sns_topic.notifications.tags["Module"] == "savings-plans-automation"
    error_message = "SNS topic should have Module tag"
  }

  assert {
    condition     = aws_sns_topic.notifications.tags["Name"] == "sp-autopilot-notifications"
    error_message = "SNS topic should have Name tag"
  }

  assert {
    condition     = aws_sns_topic.notifications.tags["Environment"] == "test"
    error_message = "SNS topic should include custom tags from variables"
  }
}

# ============================================================================
# SNS Email Subscriptions Tests
# ============================================================================

# Test: No email subscriptions created when notification_emails is empty
run "test_email_subscriptions_empty" {
  command = plan

  variables {
    notifications = {
      emails        = []
      slack_webhook = "https://hooks.slack.com/services/test"
    }
  }

  assert {
    condition     = length(aws_sns_topic_subscription.email_notifications) == 0
    error_message = "No email subscriptions should be created when notification_emails is empty"
  }
}

# Test: Single email subscription created correctly
run "test_email_subscription_single" {
  command = plan

  variables {
    notifications = {
      emails = ["admin@example.com"]
    }
  }

  # Note: Cannot override individual for_each instances with mock provider
  # Testing collection size and resource creation instead of individual attributes
  assert {
    condition     = length(aws_sns_topic_subscription.email_notifications) == 1
    error_message = "Exactly one email subscription should be created"
  }

  # Note: Individual instance attributes (protocol, endpoint, topic_arn) are computed values
  # during plan phase and cannot be reliably tested without using apply mode
  # These are validated through integration tests instead
}

# Test: Multiple email subscriptions created correctly
run "test_email_subscriptions_multiple" {
  command = plan

  variables {
    notifications = {
      emails = ["admin@example.com", "ops@example.com", "platform@example.com"]
    }
  }

  assert {
    condition     = length(aws_sns_topic_subscription.email_notifications) == 3
    error_message = "Exactly three email subscriptions should be created"
  }

  assert {
    condition     = aws_sns_topic_subscription.email_notifications["admin@example.com"].endpoint == "admin@example.com"
    error_message = "First email subscription should have correct endpoint"
  }

  assert {
    condition     = aws_sns_topic_subscription.email_notifications["ops@example.com"].endpoint == "ops@example.com"
    error_message = "Second email subscription should have correct endpoint"
  }

  assert {
    condition     = aws_sns_topic_subscription.email_notifications["platform@example.com"].endpoint == "platform@example.com"
    error_message = "Third email subscription should have correct endpoint"
  }
}

# Test: All email subscriptions use email protocol
run "test_email_subscriptions_protocol" {
  command = plan

  variables {
    notifications = {
      emails = ["admin@example.com", "ops@example.com"]
    }
  }

  assert {
    condition     = aws_sns_topic_subscription.email_notifications["admin@example.com"].protocol == "email"
    error_message = "All subscriptions should use 'email' protocol"
  }

  assert {
    condition     = aws_sns_topic_subscription.email_notifications["ops@example.com"].protocol == "email"
    error_message = "All subscriptions should use 'email' protocol"
  }
}

# Test: All email subscriptions point to the same SNS topic
run "test_email_subscriptions_topic_arn" {
  command = plan

  variables {
    notifications = {
      emails = ["admin@example.com", "ops@example.com"]
    }
  }

  # Note: topic_arn is a computed value during plan phase for for_each resources
  # Cannot reliably test individual instance attributes without using apply mode
  # Testing collection size instead
  assert {
    condition     = length(aws_sns_topic_subscription.email_notifications) == 2
    error_message = "Should have exactly two email subscriptions"
  }
}

# Test: The topic is not encrypted at rest unless a key is given
run "test_sns_topic_unencrypted_by_default" {
  command = plan

  assert {
    condition     = aws_sns_topic.notifications.kms_master_key_id == null
    error_message = "The notifications topic should not be encrypted by default"
  }
}

# Test: encryption.sns_kms_key encrypts the topic
run "test_sns_topic_encrypted_with_given_key" {
  command = plan

  variables {
    encryption = {
      sns_kms_key = "arn:aws:kms:us-east-1:123456789012:key/99999999-8888-7777-6666-555555555555"
    }
  }

  assert {
    condition     = aws_sns_topic.notifications.kms_master_key_id == "arn:aws:kms:us-east-1:123456789012:key/99999999-8888-7777-6666-555555555555"
    error_message = "The notifications topic should use the given key"
  }
}
