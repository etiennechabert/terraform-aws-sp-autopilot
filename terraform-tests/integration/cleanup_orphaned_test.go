package test

import (
	"context"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchevents"
	cwetypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchevents/types"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	kmstypes "github.com/aws/aws-sdk-go-v2/service/kms/types"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	snstypes "github.com/aws/aws-sdk-go-v2/service/sns/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	terratest_aws "github.com/gruntwork-io/terratest/modules/aws"
)

func matchesTestPrefix(name string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func containsTestPrefix(name string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.Contains(name, prefix) {
			return true
		}
	}
	return false
}

// TestCleanupAllOrphanedResources finds and removes ALL orphaned test resources
// from previous failed test runs using direct AWS API calls (not Terraform).
func TestCleanupAllOrphanedResources(t *testing.T) {
	awsRegion := "us-east-1"
	ctx := context.Background()

	t.Log(logSeparator)
	t.Log("Cleaning Up ALL Orphaned Test Resources")
	t.Log(logSeparator)

	cfg, err := terratest_aws.NewAuthenticatedSession(awsRegion)
	if err != nil {
		t.Fatalf("Failed to create AWS session: %v", err)
	}

	cleanupAllCloudWatchAlarms(ctx, t, cloudwatch.NewFromConfig(*cfg))
	cleanupAllLogGroups(ctx, t, cloudwatchlogs.NewFromConfig(*cfg))
	cleanupAllLambdaFunctions(ctx, t, lambda.NewFromConfig(*cfg))
	cleanupAllEventBridgeRules(ctx, t, cloudwatchevents.NewFromConfig(*cfg))
	cleanupAllSQSQueues(ctx, t, sqs.NewFromConfig(*cfg))
	snsClient := sns.NewFromConfig(*cfg)
	cleanupAllSNSTopics(ctx, t, snsClient)
	cleanupOrphanedSNSSubscriptions(ctx, t, snsClient)
	cleanupAllIAMRoles(ctx, t, iam.NewFromConfig(*cfg))
	cleanupAllS3Buckets(ctx, t, s3.NewFromConfig(*cfg))
	cleanupAllKMSKeys(ctx, t, kms.NewFromConfig(*cfg))

	t.Log(logSeparator)
	t.Log("Cleanup Complete")
	t.Log(logSeparator)
}

func deleteAlarms(ctx context.Context, t *testing.T, cwClient *cloudwatch.Client, alarmNames []*string) int {
	deleted := 0
	for _, alarmName := range alarmNames {
		_, err := cwClient.DeleteAlarms(ctx, &cloudwatch.DeleteAlarmsInput{
			AlarmNames: []string{aws.ToString(alarmName)},
		})
		if err != nil {
			t.Logf("  Warning: Failed to delete CloudWatch alarm %s: %v", aws.ToString(alarmName), err)
		} else {
			t.Logf("  Deleted CloudWatch alarm: %s", aws.ToString(alarmName))
			deleted++
		}
	}
	return deleted
}

func cleanupAllCloudWatchAlarms(ctx context.Context, t *testing.T, cwClient *cloudwatch.Client) {
	t.Log("\n[CloudWatch Alarms]")

	alarmPrefixes := []string{testPrefixCurrent, testPrefixOld}

	deletedCount := 0
	for _, prefix := range alarmPrefixes {
		output, err := cwClient.DescribeAlarms(ctx, &cloudwatch.DescribeAlarmsInput{
			AlarmNamePrefix: aws.String(prefix),
		})
		if err != nil {
			t.Logf("  Warning: Failed to list CloudWatch alarms with prefix %s: %v", prefix, err)
			continue
		}

		metricAlarmNames := make([]*string, len(output.MetricAlarms))
		for i, alarm := range output.MetricAlarms {
			metricAlarmNames[i] = alarm.AlarmName
		}
		deletedCount += deleteAlarms(ctx, t, cwClient, metricAlarmNames)

		compositeAlarmNames := make([]*string, len(output.CompositeAlarms))
		for i, alarm := range output.CompositeAlarms {
			compositeAlarmNames[i] = alarm.AlarmName
		}
		deletedCount += deleteAlarms(ctx, t, cwClient, compositeAlarmNames)
	}

	if deletedCount == 0 {
		t.Log("  No orphaned CloudWatch alarms found")
	}
}

func cleanupAllLogGroups(ctx context.Context, t *testing.T, cwlClient *cloudwatchlogs.Client) {
	t.Log("\n[CloudWatch Log Groups]")

	logGroupPrefixes := []string{
		"/aws/lambda/" + testPrefixCurrent,
		"/aws/lambda/" + testPrefixOld,
	}

	deletedCount := 0
	for _, prefix := range logGroupPrefixes {
		output, err := cwlClient.DescribeLogGroups(ctx, &cloudwatchlogs.DescribeLogGroupsInput{
			LogGroupNamePrefix: aws.String(prefix),
		})
		if err != nil {
			t.Logf("  Warning: Failed to list log groups with prefix %s: %v", prefix, err)
			continue
		}

		for _, logGroup := range output.LogGroups {
			_, err := cwlClient.DeleteLogGroup(ctx, &cloudwatchlogs.DeleteLogGroupInput{
				LogGroupName: logGroup.LogGroupName,
			})
			if err != nil {
				t.Logf("  Warning: Failed to delete log group %s: %v", *logGroup.LogGroupName, err)
			} else {
				t.Logf("  Deleted log group: %s", *logGroup.LogGroupName)
				deletedCount++
			}
		}
	}

	if deletedCount == 0 {
		t.Log("  No orphaned log groups found")
	}
}

func cleanupAllLambdaFunctions(ctx context.Context, t *testing.T, lambdaClient *lambda.Client) {
	t.Log("\n[Lambda Functions]")

	output, err := lambdaClient.ListFunctions(ctx, &lambda.ListFunctionsInput{})
	if err != nil {
		t.Logf("  Warning: Failed to list Lambda functions: %v", err)
		return
	}

	deleted := false
	testPrefixes := []string{testPrefixCurrentDash, testPrefixOld}

	for _, function := range output.Functions {
		if matchesTestPrefix(*function.FunctionName, testPrefixes) {
			_, err := lambdaClient.DeleteFunction(ctx, &lambda.DeleteFunctionInput{
				FunctionName: function.FunctionName,
			})
			if err != nil {
				t.Logf("  Warning: Failed to delete Lambda function %s: %v", *function.FunctionName, err)
			} else {
				t.Logf("  Deleted Lambda function: %s", *function.FunctionName)
				deleted = true
			}
		}
	}

	if !deleted {
		t.Log("  No orphaned Lambda functions found")
	}
}

func deleteEventBridgeRule(ctx context.Context, t *testing.T, eventsClient *cloudwatchevents.Client, rule cwetypes.Rule) bool {
	targetsOutput, err := eventsClient.ListTargetsByRule(ctx, &cloudwatchevents.ListTargetsByRuleInput{
		Rule: rule.Name,
	})
	if err == nil && len(targetsOutput.Targets) > 0 {
		targetIDs := make([]string, len(targetsOutput.Targets))
		for i, target := range targetsOutput.Targets {
			targetIDs[i] = aws.ToString(target.Id)
		}
		_, err = eventsClient.RemoveTargets(ctx, &cloudwatchevents.RemoveTargetsInput{
			Rule: rule.Name,
			Ids:  targetIDs,
		})
		if err != nil {
			t.Logf("  Warning: Failed to remove targets from rule %s: %v", *rule.Name, err)
		}
	}

	_, err = eventsClient.DeleteRule(ctx, &cloudwatchevents.DeleteRuleInput{
		Name: rule.Name,
	})
	if err != nil {
		t.Logf("  Warning: Failed to delete EventBridge rule %s: %v", *rule.Name, err)
		return false
	}
	t.Logf("  Deleted EventBridge rule: %s", *rule.Name)
	return true
}

func cleanupAllEventBridgeRules(ctx context.Context, t *testing.T, eventsClient *cloudwatchevents.Client) {
	t.Log("\n[EventBridge Rules]")

	rulePrefixes := []string{testPrefixCurrent, testPrefixOld}

	deletedCount := 0
	for _, prefix := range rulePrefixes {
		output, err := eventsClient.ListRules(ctx, &cloudwatchevents.ListRulesInput{
			NamePrefix: aws.String(prefix),
		})
		if err != nil {
			t.Logf("  Warning: Failed to list EventBridge rules with prefix %s: %v", prefix, err)
			continue
		}

		for _, rule := range output.Rules {
			if deleteEventBridgeRule(ctx, t, eventsClient, rule) {
				deletedCount++
			}
		}
	}

	if deletedCount == 0 {
		t.Log("  No orphaned EventBridge rules found")
	}
}

func cleanupAllSQSQueues(ctx context.Context, t *testing.T, sqsClient *sqs.Client) {
	t.Log("\n[SQS Queues]")

	prefixes := []string{testPrefixCurrent, testPrefixOld}

	deletedCount := 0
	for _, prefix := range prefixes {
		output, err := sqsClient.ListQueues(ctx, &sqs.ListQueuesInput{
			QueueNamePrefix: aws.String(prefix),
		})
		if err != nil {
			t.Logf("  Warning: Failed to list SQS queues with prefix %s: %v", prefix, err)
			continue
		}

		for _, queueURL := range output.QueueUrls {
			_, err := sqsClient.DeleteQueue(ctx, &sqs.DeleteQueueInput{
				QueueUrl: aws.String(queueURL),
			})
			if err != nil {
				t.Logf("  Warning: Failed to delete SQS queue %s: %v", queueURL, err)
			} else {
				t.Logf("  Deleted SQS queue: %s", queueURL)
				deletedCount++
			}
		}
	}

	if deletedCount == 0 {
		t.Log("  No orphaned SQS queues found")
	}
}

func deleteSNSTopic(ctx context.Context, t *testing.T, snsClient *sns.Client, topic snstypes.Topic) bool {
	subsOutput, err := snsClient.ListSubscriptionsByTopic(ctx, &sns.ListSubscriptionsByTopicInput{
		TopicArn: topic.TopicArn,
	})
	if err == nil {
		for _, sub := range subsOutput.Subscriptions {
			_, _ = snsClient.Unsubscribe(ctx, &sns.UnsubscribeInput{
				SubscriptionArn: sub.SubscriptionArn,
			})
			t.Logf("  Deleted subscription: %s", *sub.SubscriptionArn)
		}
	}

	_, err = snsClient.DeleteTopic(ctx, &sns.DeleteTopicInput{
		TopicArn: topic.TopicArn,
	})
	if err != nil {
		t.Logf("  Warning: Failed to delete SNS topic %s: %v", *topic.TopicArn, err)
		return false
	}
	t.Logf("  Deleted SNS topic: %s", *topic.TopicArn)
	return true
}

func cleanupAllSNSTopics(ctx context.Context, t *testing.T, snsClient *sns.Client) {
	t.Log("\n[SNS Topics & Subscriptions]")

	output, err := snsClient.ListTopics(ctx, &sns.ListTopicsInput{})
	if err != nil {
		t.Logf("  Warning: Failed to list SNS topics: %v", err)
		return
	}

	deleted := false
	testPrefixes := []string{testPrefixCurrentDash, testPrefixOld}

	for _, topic := range output.Topics {
		if containsTestPrefix(*topic.TopicArn, testPrefixes) {
			if deleteSNSTopic(ctx, t, snsClient, topic) {
				deleted = true
			}
		}
	}

	if !deleted {
		t.Log("  No orphaned SNS topics/subscriptions found")
	}
}

func deleteOrphanedSubscription(ctx context.Context, t *testing.T, snsClient *sns.Client, sub snstypes.Subscription, testPrefixes []string) bool {
	if *sub.SubscriptionArn == "PendingConfirmation" {
		return false
	}
	if !containsTestPrefix(*sub.TopicArn, testPrefixes) {
		return false
	}
	_, err := snsClient.Unsubscribe(ctx, &sns.UnsubscribeInput{
		SubscriptionArn: sub.SubscriptionArn,
	})
	if err != nil {
		t.Logf("  Warning: Failed to unsubscribe %s: %v", *sub.SubscriptionArn, err)
		return false
	}
	t.Logf("  Deleted orphaned subscription: %s", *sub.SubscriptionArn)
	return true
}

func cleanupOrphanedSNSSubscriptions(ctx context.Context, t *testing.T, snsClient *sns.Client) {
	t.Log("\n[Orphaned SNS Subscriptions]")

	testPrefixes := []string{testPrefixCurrentDash, testPrefixOld}
	deletedCount := 0
	var nextToken *string

	for {
		input := &sns.ListSubscriptionsInput{}
		if nextToken != nil {
			input.NextToken = nextToken
		}

		output, err := snsClient.ListSubscriptions(ctx, input)
		if err != nil {
			t.Logf("  Warning: Failed to list SNS subscriptions: %v", err)
			return
		}

		for _, sub := range output.Subscriptions {
			if deleteOrphanedSubscription(ctx, t, snsClient, sub, testPrefixes) {
				deletedCount++
			}
		}

		if output.NextToken == nil {
			break
		}
		nextToken = output.NextToken
	}

	if deletedCount == 0 {
		t.Log("  No orphaned SNS subscriptions found")
	}
}

func deleteIAMRole(ctx context.Context, t *testing.T, iamClient *iam.Client, role iamtypes.Role) bool {
	policiesOutput, err := iamClient.ListAttachedRolePolicies(ctx, &iam.ListAttachedRolePoliciesInput{
		RoleName: role.RoleName,
	})
	if err == nil {
		for _, policy := range policiesOutput.AttachedPolicies {
			_, _ = iamClient.DetachRolePolicy(ctx, &iam.DetachRolePolicyInput{
				RoleName:  role.RoleName,
				PolicyArn: policy.PolicyArn,
			})
		}
	}

	inlinePoliciesOutput, err := iamClient.ListRolePolicies(ctx, &iam.ListRolePoliciesInput{
		RoleName: role.RoleName,
	})
	if err == nil {
		for _, policyName := range inlinePoliciesOutput.PolicyNames {
			_, _ = iamClient.DeleteRolePolicy(ctx, &iam.DeleteRolePolicyInput{
				RoleName:   role.RoleName,
				PolicyName: aws.String(policyName),
			})
		}
	}

	_, err = iamClient.DeleteRole(ctx, &iam.DeleteRoleInput{
		RoleName: role.RoleName,
	})
	if err != nil {
		t.Logf("  Warning: Failed to delete IAM role %s: %v", *role.RoleName, err)
		return false
	}
	t.Logf("  Deleted IAM role: %s", *role.RoleName)
	return true
}

func cleanupAllIAMRoles(ctx context.Context, t *testing.T, iamClient *iam.Client) {
	t.Log("\n[IAM Roles]")

	output, err := iamClient.ListRoles(ctx, &iam.ListRolesInput{
		PathPrefix: aws.String("/"),
	})
	if err != nil {
		t.Logf("  Warning: Failed to list IAM roles: %v", err)
		return
	}

	deleted := false
	testPrefixes := []string{testPrefixCurrentDash, testPrefixOld}

	for _, role := range output.Roles {
		if matchesTestPrefix(*role.RoleName, testPrefixes) {
			if deleteIAMRole(ctx, t, iamClient, role) {
				deleted = true
			}
		}
	}

	if !deleted {
		t.Log("  No orphaned IAM roles found")
	}
}

func deleteS3Bucket(ctx context.Context, t *testing.T, s3Client *s3.Client, bucket s3types.Bucket) bool {
	listObjectsOutput, err := s3Client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket: bucket.Name,
	})
	if err == nil {
		for _, object := range listObjectsOutput.Contents {
			_, _ = s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
				Bucket: bucket.Name,
				Key:    object.Key,
			})
		}
	}

	listVersionsOutput, err := s3Client.ListObjectVersions(ctx, &s3.ListObjectVersionsInput{
		Bucket: bucket.Name,
	})
	if err == nil {
		for _, version := range listVersionsOutput.Versions {
			_, _ = s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
				Bucket:    bucket.Name,
				Key:       version.Key,
				VersionId: version.VersionId,
			})
		}
		for _, marker := range listVersionsOutput.DeleteMarkers {
			_, _ = s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
				Bucket:    bucket.Name,
				Key:       marker.Key,
				VersionId: marker.VersionId,
			})
		}
	}

	_, err = s3Client.DeleteBucket(ctx, &s3.DeleteBucketInput{
		Bucket: bucket.Name,
	})
	if err != nil {
		t.Logf("  Warning: Failed to delete S3 bucket %s: %v", *bucket.Name, err)
		return false
	}
	t.Logf("  Deleted S3 bucket: %s", *bucket.Name)
	return true
}

func cleanupAllS3Buckets(ctx context.Context, t *testing.T, s3Client *s3.Client) {
	t.Log("\n[S3 Buckets]")

	output, err := s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		t.Logf("  Warning: Failed to list S3 buckets: %v", err)
		return
	}

	deleted := false
	testPrefixes := []string{testPrefixCurrentDash, testPrefixOld}

	for _, bucket := range output.Buckets {
		if matchesTestPrefix(*bucket.Name, testPrefixes) {
			if deleteS3Bucket(ctx, t, s3Client, bucket) {
				deleted = true
			}
		}
	}

	if !deleted {
		t.Log("  No orphaned S3 buckets found")
	}
}

// deleteKMSAlias removes a test stack's key alias, and schedules its key for deletion
// after KMS's 7-day minimum: keys can't be deleted at once.
func deleteKMSAlias(ctx context.Context, t *testing.T, kmsClient *kms.Client, alias kmstypes.AliasListEntry) bool {
	_, err := kmsClient.DeleteAlias(ctx, &kms.DeleteAliasInput{AliasName: alias.AliasName})
	if err != nil {
		t.Logf("  Warning: Failed to delete KMS alias %s: %v", aws.ToString(alias.AliasName), err)
		return false
	}
	t.Logf("  Deleted KMS alias: %s", aws.ToString(alias.AliasName))

	if alias.TargetKeyId == nil {
		return true
	}
	_, err = kmsClient.ScheduleKeyDeletion(ctx, &kms.ScheduleKeyDeletionInput{
		KeyId:               alias.TargetKeyId,
		PendingWindowInDays: aws.Int32(7),
	})
	if err != nil {
		t.Logf("  Warning: Failed to schedule deletion of KMS key %s: %v", aws.ToString(alias.TargetKeyId), err)
	} else {
		t.Logf("  Scheduled deletion of KMS key: %s", aws.ToString(alias.TargetKeyId))
	}
	return true
}

// cleanupAllKMSKeys finds KMS keys left by test stacks (older module versions
// created a notifications key) by alias.
func cleanupAllKMSKeys(ctx context.Context, t *testing.T, kmsClient *kms.Client) {
	t.Log("\n[KMS Keys]")

	aliasPrefixes := []string{"alias/" + testPrefixCurrent, "alias/" + testPrefixOld}

	var orphaned []kmstypes.AliasListEntry
	paginator := kms.NewListAliasesPaginator(kmsClient, &kms.ListAliasesInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			t.Logf("  Warning: Failed to list KMS aliases: %v", err)
			return
		}
		for _, alias := range page.Aliases {
			if matchesTestPrefix(aws.ToString(alias.AliasName), aliasPrefixes) {
				orphaned = append(orphaned, alias)
			}
		}
	}

	deletedCount := 0
	for _, alias := range orphaned {
		if deleteKMSAlias(ctx, t, kmsClient, alias) {
			deletedCount++
		}
	}

	if deletedCount == 0 {
		t.Log("  No orphaned KMS keys found")
	}
}
