package pkg

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	v1 "k8s.io/api/batch/v1"
)

type defaultBehaviorValue string

const (
	defaultBehaviorInclude      defaultBehaviorValue = "include"
	defaultBehaviorExclude      defaultBehaviorValue = "exclude"
	defaultBehaviorNoneProvided defaultBehaviorValue = ""
)

type CronitorAnnotation string

const (
	AnnotationInclude                  CronitorAnnotation = "k8s.monitor.io/include"
	LegacyAnnotationInclude            CronitorAnnotation = "k8s.cronitor.io/include"

	AnnotationExclude                  CronitorAnnotation = "k8s.monitor.io/exclude"
	LegacyAnnotationExclude            CronitorAnnotation = "k8s.cronitor.io/exclude"

	AnnotationEnvironment              CronitorAnnotation = "k8s.monitor.io/env"
	LegacyAnnotationEnvironment        CronitorAnnotation = "k8s.cronitor.io/env"

	AnnotationTags                     CronitorAnnotation = "k8s.monitor.io/tags"
	LegacyAnnotationTags               CronitorAnnotation = "k8s.cronitor.io/tags"

	AnnotationKey                      CronitorAnnotation = "k8s.monitor.io/key"
	LegacyAnnotationKey                CronitorAnnotation = "k8s.cronitor.io/key"
	AnnotationCronitorID               CronitorAnnotation = "k8s.cronitor.io/cronitor-id"

	AnnotationName                     CronitorAnnotation = "k8s.monitor.io/name"
	LegacyAnnotationName               CronitorAnnotation = "k8s.cronitor.io/name"
	AnnotationCronitorName             CronitorAnnotation = "k8s.cronitor.io/cronitor-name"

	AnnotationGroup                    CronitorAnnotation = "k8s.monitor.io/group"
	LegacyAnnotationGroup              CronitorAnnotation = "k8s.cronitor.io/group"
	AnnotationCronitorGroup            CronitorAnnotation = "k8s.cronitor.io/cronitor-group"

	AnnotationNotify                   CronitorAnnotation = "k8s.monitor.io/notify"
	LegacyAnnotationNotify             CronitorAnnotation = "k8s.cronitor.io/notify"
	AnnotationCronitorNotify           CronitorAnnotation = "k8s.cronitor.io/cronitor-notify"

	AnnotationGraceSeconds             CronitorAnnotation = "k8s.monitor.io/grace-seconds"
	LegacyAnnotationGraceSeconds       CronitorAnnotation = "k8s.cronitor.io/grace-seconds"
	AnnotationCronitorGraceSeconds     CronitorAnnotation = "k8s.cronitor.io/cronitor-grace-seconds"

	AnnotationNote                     CronitorAnnotation = "k8s.monitor.io/note"
	LegacyAnnotationNote               CronitorAnnotation = "k8s.cronitor.io/note"

	AnnotationKeyInference             CronitorAnnotation = "k8s.monitor.io/key-inference"
	LegacyAnnotationKeyInference       CronitorAnnotation = "k8s.cronitor.io/key-inference"
	AnnotationIDInference              CronitorAnnotation = "k8s.cronitor.io/id-inference"

	AnnotationNamePrefix               CronitorAnnotation = "k8s.monitor.io/name-prefix"
	LegacyAnnotationNamePrefix         CronitorAnnotation = "k8s.cronitor.io/name-prefix"

	AnnotationLogCompleteEvent         CronitorAnnotation = "k8s.monitor.io/log-complete-event"
	LegacyAnnotationLogCompleteEvent   CronitorAnnotation = "k8s.cronitor.io/log-complete-event"

	AnnotationSendPodStartEvent        CronitorAnnotation = "k8s.monitor.io/send-pod-start-event"
	LegacyAnnotationSendPodStartEvent  CronitorAnnotation = "k8s.cronitor.io/send-pod-start-event"

	AnnotationMetricDuration           CronitorAnnotation = "k8s.monitor.io/metric.duration"
	LegacyAnnotationMetricDuration     CronitorAnnotation = "k8s.cronitor.io/metric.duration"
)

type CronitorConfigParser struct {
	cronjob *v1.CronJob
}

func NewCronitorConfigParser(cronjob *v1.CronJob) CronitorConfigParser {
	return CronitorConfigParser{
		cronjob: cronjob,
	}
}

// getAnnotation retrieves an annotation value by checking keys in priority order
// (k8s.monitor.io/* primary, k8s.cronitor.io/* and k8s.cronitor.io/cronitor-* fallbacks).
func (cronitorParser CronitorConfigParser) getAnnotation(keys ...CronitorAnnotation) (string, bool) {
	for _, key := range keys {
		if value, ok := cronitorParser.cronjob.Annotations[string(key)]; ok {
			return value, true
		}
	}
	return "", false
}

func (cronitorParser CronitorConfigParser) GetEnvironment() string {
	if env, ok := cronitorParser.getAnnotation(AnnotationEnvironment, LegacyAnnotationEnvironment); ok && env != "" {
		return env
	}
	if defaultEnvironment := os.Getenv("DEFAULT_ENV"); defaultEnvironment != "" {
		return defaultEnvironment
	}
	return ""
}

func (cronitorParser CronitorConfigParser) GetSchedule() string {
	return cronitorParser.cronjob.Spec.Schedule
}

// GetTimezone returns the timezone from the CronJob spec if set.
// Returns empty string if no timezone is specified.
func (cronitorParser CronitorConfigParser) GetTimezone() string {
	if cronitorParser.cronjob.Spec.TimeZone != nil {
		return *cronitorParser.cronjob.Spec.TimeZone
	}
	return ""
}

func (cronitorParser CronitorConfigParser) GetTags() []string {
	var tagList []string

	// Get tags from Helm chart (via the environment)
	if stringEnvTagList := os.Getenv("TAGS"); stringEnvTagList != "" {
		for _, value := range strings.Split(stringEnvTagList, ",") {
			tagList = append(tagList, strings.TrimSpace(value))
		}
	}

	// Get tags from CronJob annotations
	if stringTagList, ok := cronitorParser.getAnnotation(AnnotationTags, LegacyAnnotationTags); ok && stringTagList != "" {
		for _, value := range strings.Split(stringTagList, ",") {
			tagList = append(tagList, strings.TrimSpace(value))
		}
	}

	return tagList
}

// GetSpecifiedCronitorID returns the pre-specified monitor key, if provided as an annotation.
func (cronitorParser CronitorConfigParser) GetSpecifiedCronitorID() string {
	if assignedId, ok := cronitorParser.getAnnotation(AnnotationKey, LegacyAnnotationKey, AnnotationCronitorID); ok && assignedId != "" {
		return assignedId
	}

	return ""
}

// GetCronitorID returns the monitor ID for the CronJob, defaulting to the Kubernetes UID.
func (cronitorParser CronitorConfigParser) GetCronitorID() string {
	inference := "k8s"

	if specifiedId := cronitorParser.GetSpecifiedCronitorID(); specifiedId != "" {
		return specifiedId
	}

	if annotation, ok := cronitorParser.getAnnotation(AnnotationKeyInference, LegacyAnnotationKeyInference, AnnotationIDInference); ok && annotation != "" {
		inference = annotation
	}

	switch inference {
	case "name":
		return generateHashFromName(cronitorParser.GetCronitorName())
	default:
		return string(cronitorParser.cronjob.GetUID())
	}
}

// GetSpecifiedCronitorName returns the pre-specified monitor name annotation if set.
func (cronitorParser CronitorConfigParser) GetSpecifiedCronitorName() string {
	if assignedName, ok := cronitorParser.getAnnotation(AnnotationName, LegacyAnnotationName, AnnotationCronitorName); ok && assignedName != "" {
		return assignedName
	}

	return ""
}

// GetCronitorName returns the monitor name, defaulting to namespace/name.
func (cronitorParser CronitorConfigParser) GetCronitorName() string {
	prefix := "namespace"

	if specifiedName := cronitorParser.GetSpecifiedCronitorName(); specifiedName != "" {
		return specifiedName
	}

	if annotation, ok := cronitorParser.getAnnotation(AnnotationNamePrefix, LegacyAnnotationNamePrefix); ok && annotation != "" {
		prefix = annotation
	}

	switch prefix {
	case "namespace":
		return fmt.Sprintf("%s/%s", cronitorParser.cronjob.Namespace, cronitorParser.cronjob.Name)
	case "none":
		return cronitorParser.cronjob.Name
	default:
		return fmt.Sprintf("%s%s", prefix, cronitorParser.cronjob.Name)
	}
}

func (cronitorParser CronitorConfigParser) getDefaultBehavior() defaultBehaviorValue {
	defaultBehavior := defaultBehaviorValue(os.Getenv("DEFAULT_BEHAVIOR"))
	if defaultBehavior == defaultBehaviorNoneProvided {
		defaultBehavior = defaultBehaviorInclude
	}
	return defaultBehavior
}

func (cronitorParser CronitorConfigParser) IsCronJobIncluded() (bool, error) {
	defaultBehavior := cronitorParser.getDefaultBehavior()

	switch defaultBehavior {
	case defaultBehaviorExclude:
		raw, ok := cronitorParser.getAnnotation(AnnotationInclude, LegacyAnnotationInclude)
		if !ok {
			return false, nil
		}
		return strconv.ParseBool(raw)
	case defaultBehaviorInclude:
		raw, ok := cronitorParser.getAnnotation(AnnotationExclude, LegacyAnnotationExclude)
		if !ok {
			return true, nil
		}
		returnBool, err := strconv.ParseBool(raw)
		return !returnBool, err
	default:
		return false, fmt.Errorf("invalid DEFAULT_BEHAVIOR value of \"%s\" provided", defaultBehavior)
	}
}

// GetNotify returns the notification list keys for this CronJob.
func (cronitorParser CronitorConfigParser) GetNotify() []string {
	var notifications []string

	if stringNotificationList, ok := cronitorParser.getAnnotation(AnnotationNotify, LegacyAnnotationNotify, AnnotationCronitorNotify); ok {
		for _, value := range strings.Split(stringNotificationList, ",") {
			notifications = append(notifications, strings.TrimSpace(value))
		}
	}
	return notifications
}

// GetGroup returns the group key for this CronJob.
func (cronitorParser CronitorConfigParser) GetGroup() string {
	if group, ok := cronitorParser.getAnnotation(AnnotationGroup, LegacyAnnotationGroup, AnnotationCronitorGroup); ok {
		return group
	}
	return ""
}

// GetGraceSeconds returns the grace seconds for this CronJob.
func (cronitorParser CronitorConfigParser) GetGraceSeconds() int {
	if graceSeconds, ok := cronitorParser.getAnnotation(AnnotationGraceSeconds, LegacyAnnotationGraceSeconds, AnnotationCronitorGraceSeconds); ok {
		graceSecondsInt, err := strconv.Atoi(graceSeconds)
		if err != nil {
			return -1
		}
		return graceSecondsInt
	}
	return -1
}

// GetNote returns the default note for this CronJob's monitor.
func (cronitorParser CronitorConfigParser) GetNote() string {
	if note, ok := cronitorParser.getAnnotation(AnnotationNote, LegacyAnnotationNote); ok {
		return note
	}
	return ""
}

// LogCompleteEvent determines whether job completion events should be sent as log events (true)
// or as state=complete telemetry (false).
func (cronitorParser CronitorConfigParser) LogCompleteEvent() (bool, error) {
	if raw, ok := cronitorParser.getAnnotation(AnnotationLogCompleteEvent, LegacyAnnotationLogCompleteEvent); ok {
		logCompleteEvent, err := strconv.ParseBool(raw)
		if err != nil {
			return false, err
		}
		return logCompleteEvent, nil
	}

	return false, nil
}

// SendPodStartEvent returns whether Pod "Started" events should generate run telemetry.
func (cronitorParser CronitorConfigParser) SendPodStartEvent() bool {
	if raw, ok := cronitorParser.getAnnotation(AnnotationSendPodStartEvent, LegacyAnnotationSendPodStartEvent); ok {
		val, err := strconv.ParseBool(raw)
		if err != nil {
			return false
		}
		return val
	}
	return false
}

// GetMetricDuration returns the raw metric.duration annotation value.
func (cronitorParser CronitorConfigParser) GetMetricDuration() string {
	if val, ok := cronitorParser.getAnnotation(AnnotationMetricDuration, LegacyAnnotationMetricDuration); ok {
		return val
	}
	return ""
}
