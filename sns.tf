# SNS topic for notifications

# Not encrypted at rest unless encryption.sns_kms_key is set: the messages are purchase
# and coverage summaries, delivered over TLS, and a customer managed key costs $1/month.
#tfsec:ignore:aws-sns-enable-topic-encryption
# checkov:skip=CKV_AWS_26:Encryption is opt-in via encryption.sns_kms_key
resource "aws_sns_topic" "notifications" {
  name              = "${local.module_name}-notifications"
  display_name      = "AWS Savings Plans Automation Notifications"
  kms_master_key_id = local.sns_kms_key # null unless encryption.sns_kms_key is set

  tags = merge(
    local.common_tags,
    {
      Name = "${local.module_name}-notifications"
    }
  )
}


resource "aws_sns_topic_subscription" "email_notifications" {
  for_each = toset(local.notification_emails)

  topic_arn = aws_sns_topic.notifications.arn
  protocol  = "email"
  endpoint  = each.value
}
