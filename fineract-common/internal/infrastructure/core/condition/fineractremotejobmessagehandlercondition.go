package condition

import (
	"log"

	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

// FineractRemoteJobMessageHandlerCondition validates the remote job message
// handler configuration.
type FineractRemoteJobMessageHandlerCondition struct {
	properties *finconfig.FineractProperties
}

func NewFineractRemoteJobMessageHandlerCondition(properties *finconfig.FineractProperties) *FineractRemoteJobMessageHandlerCondition {
	return &FineractRemoteJobMessageHandlerCondition{properties: properties}
}

func (c *FineractRemoteJobMessageHandlerCondition) springEventsEnabled() bool {
	if c.properties == nil || c.properties.RemoteJobMessageHandler == nil ||
		c.properties.RemoteJobMessageHandler.SpringEvents == nil {
		return false
	}
	return c.properties.RemoteJobMessageHandler.SpringEvents.Enabled
}

func (c *FineractRemoteJobMessageHandlerCondition) jmsEnabled() bool {
	if c.properties == nil || c.properties.RemoteJobMessageHandler == nil ||
		c.properties.RemoteJobMessageHandler.JMS == nil {
		return false
	}
	return c.properties.RemoteJobMessageHandler.JMS.Enabled
}

func (c *FineractRemoteJobMessageHandlerCondition) Matches() bool {
	isSpringEventsEnabled := c.springEventsEnabled()
	conditionFails := false
	if c.isAnyMessageHandlerConfigured() && c.isBatchInstance() {
		if !c.isOnlyOneMessageHandlerEnabled() {
			conditionFails = true
			log.Printf("error: For remote partitioning jobs exactly one Message Handler must be enabled.")
		} else if isSpringEventsEnabled && !c.isBatchManagerAndWorkerTogether() {
			conditionFails = true
			log.Printf("error: If Spring Event Message Handler is enabled, the instance must be Batch Manager and Batch Worker too.")
		}
	}
	return conditionFails
}

func (c *FineractRemoteJobMessageHandlerCondition) isOnlyOneMessageHandlerEnabled() bool {
	return c.springEventsEnabled() != c.jmsEnabled()
}

func (c *FineractRemoteJobMessageHandlerCondition) isAnyMessageHandlerConfigured() bool {
	return c.springEventsEnabled() || c.jmsEnabled()
}

func (c *FineractRemoteJobMessageHandlerCondition) isBatchInstance() bool {
	return c.properties.Mode.IsBatchManagerEnabled() || c.properties.Mode.IsBatchWorkerEnabled()
}

func (c *FineractRemoteJobMessageHandlerCondition) isBatchManagerAndWorkerTogether() bool {
	return c.properties.Mode.IsBatchManagerEnabled() && c.properties.Mode.IsBatchWorkerEnabled()
}
