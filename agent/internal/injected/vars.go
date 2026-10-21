package injected

import "Billy/domain/injection"

var (
	RawEnc    = ""
	RawEncKey = ""

	RawBranchPath          = ""
	RawEncryptionKeys      = ""
	RawCloudStorageName    = ""
	RawCloudStorageToken   = ""
	RawControlChannelName  = ""
	RawControlChannelToken = ""

	LocaleEnGzB64 = ""
	LocaleRuGzB64 = ""
)

func LocaleData() map[string]string {
	if LocaleEnGzB64 != "" && LocaleRuGzB64 != "" {
		return map[string]string{
			"en": LocaleEnGzB64,
			"ru": LocaleRuGzB64,
		}
	}
	return nil
}

func init() {
	if RawEnc == "" || RawEncKey == "" {
		return
	}
	payload, err := injection.Unseal(RawEnc, RawEncKey)
	if err != nil {
		return
	}

	RawControlChannelName = payload.ControlChannelName
	RawControlChannelToken = payload.ControlChannelToken
	RawBranchPath = payload.BranchPath
	RawCloudStorageName = payload.CloudStorageName
	RawCloudStorageToken = payload.CloudStorageToken
	RawEncryptionKeys = payload.EncryptionKeysJSON
}
