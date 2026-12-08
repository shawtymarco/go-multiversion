package packetio

import "github.com/sandertv/gophertunnel/minecraft/protocol"

// ServerJoinInformation2225 encodes the optional StartGame join information used
// by protocols 2193 and 2225. Native 2259 appended ManagedChatJoinInfo, which
// historical clients cannot read and which is therefore never written or set.
func ServerJoinInformation2225(io protocol.IO, info *protocol.Optional[protocol.ServerJoinInformation], reading bool) {
	protocol.OptionalFunc(io, info, func(x *protocol.ServerJoinInformation) {
		protocol.OptionalMarshaler(io, &x.GatheringJoinInfo)
		protocol.OptionalMarshaler(io, &x.StoreEntryPointInfo)
		protocol.OptionalMarshaler(io, &x.PresenceInfo)
		if reading {
			x.ManagedChatJoinInfo = protocol.Optional[protocol.ManagedChatJoinInfo]{}
		}
	})
}
