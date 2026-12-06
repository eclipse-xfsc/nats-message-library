package messaging

import "github.com/eclipse-xfsc/nats-message-library/common"

const (
	StorePresentationType = "storage.service.presentation"
	StoreCredentialType   = "storage.service.credential"
	StorageTopic          = "storage.service.store"
)

// HolderBinding identifies the key bound to a credential. It contains no private key material.
// Consumers must verify the reference against the credential binding and authorized key context.
type HolderBinding struct {
	Namespace     string `json:"namespace"`
	Group         string `json:"group"`
	KeyId         string `json:"keyId"`
	JWKThumbprint string `json:"jwkThumbprint,omitempty"`
}

type StorageServiceStoreMessage struct {
	common.Request
	AccountId     string         `json:"accountId"`
	Type          string         `json:"type"`
	Payload       []byte         `json:"payload"`
	ContentType   string         `json:"contentType"`
	Region        string         `json:"region"`
	Country       string         `json:"country"`
	Id            string         `json:"id"`
	HolderBinding *HolderBinding `json:"holderBinding,omitempty"`
}
