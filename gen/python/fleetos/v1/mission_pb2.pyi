from fleetos.v1 import common_pb2 as _common_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from typing import ClassVar as _ClassVar, Iterable as _Iterable, Mapping as _Mapping, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class MissionState(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    MISSION_STATE_UNSPECIFIED: _ClassVar[MissionState]
    MISSION_STATE_QUEUED: _ClassVar[MissionState]
    MISSION_STATE_ASSIGNED: _ClassVar[MissionState]
    MISSION_STATE_RUNNING: _ClassVar[MissionState]
    MISSION_STATE_COMPLETED: _ClassVar[MissionState]
    MISSION_STATE_FAILED: _ClassVar[MissionState]
    MISSION_STATE_CANCELLED: _ClassVar[MissionState]
MISSION_STATE_UNSPECIFIED: MissionState
MISSION_STATE_QUEUED: MissionState
MISSION_STATE_ASSIGNED: MissionState
MISSION_STATE_RUNNING: MissionState
MISSION_STATE_COMPLETED: MissionState
MISSION_STATE_FAILED: MissionState
MISSION_STATE_CANCELLED: MissionState

class Mission(_message.Message):
    __slots__ = ("mission_id", "required_capability", "destination", "state", "assigned_robot_id", "created_at", "updated_at", "failure_reason")
    MISSION_ID_FIELD_NUMBER: _ClassVar[int]
    REQUIRED_CAPABILITY_FIELD_NUMBER: _ClassVar[int]
    DESTINATION_FIELD_NUMBER: _ClassVar[int]
    STATE_FIELD_NUMBER: _ClassVar[int]
    ASSIGNED_ROBOT_ID_FIELD_NUMBER: _ClassVar[int]
    CREATED_AT_FIELD_NUMBER: _ClassVar[int]
    UPDATED_AT_FIELD_NUMBER: _ClassVar[int]
    FAILURE_REASON_FIELD_NUMBER: _ClassVar[int]
    mission_id: str
    required_capability: str
    destination: _common_pb2.Pose2D
    state: MissionState
    assigned_robot_id: str
    created_at: _timestamp_pb2.Timestamp
    updated_at: _timestamp_pb2.Timestamp
    failure_reason: str
    def __init__(self, mission_id: _Optional[str] = ..., required_capability: _Optional[str] = ..., destination: _Optional[_Union[_common_pb2.Pose2D, _Mapping]] = ..., state: _Optional[_Union[MissionState, str]] = ..., assigned_robot_id: _Optional[str] = ..., created_at: _Optional[_Union[_timestamp_pb2.Timestamp, _Mapping]] = ..., updated_at: _Optional[_Union[_timestamp_pb2.Timestamp, _Mapping]] = ..., failure_reason: _Optional[str] = ...) -> None: ...

class CreateMissionRequest(_message.Message):
    __slots__ = ("required_capability", "destination")
    REQUIRED_CAPABILITY_FIELD_NUMBER: _ClassVar[int]
    DESTINATION_FIELD_NUMBER: _ClassVar[int]
    required_capability: str
    destination: _common_pb2.Pose2D
    def __init__(self, required_capability: _Optional[str] = ..., destination: _Optional[_Union[_common_pb2.Pose2D, _Mapping]] = ...) -> None: ...

class CreateMissionResponse(_message.Message):
    __slots__ = ("mission",)
    MISSION_FIELD_NUMBER: _ClassVar[int]
    mission: Mission
    def __init__(self, mission: _Optional[_Union[Mission, _Mapping]] = ...) -> None: ...

class GetMissionRequest(_message.Message):
    __slots__ = ("mission_id",)
    MISSION_ID_FIELD_NUMBER: _ClassVar[int]
    mission_id: str
    def __init__(self, mission_id: _Optional[str] = ...) -> None: ...

class GetMissionResponse(_message.Message):
    __slots__ = ("mission",)
    MISSION_FIELD_NUMBER: _ClassVar[int]
    mission: Mission
    def __init__(self, mission: _Optional[_Union[Mission, _Mapping]] = ...) -> None: ...

class ListMissionsRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class ListMissionsResponse(_message.Message):
    __slots__ = ("missions",)
    MISSIONS_FIELD_NUMBER: _ClassVar[int]
    missions: _containers.RepeatedCompositeFieldContainer[Mission]
    def __init__(self, missions: _Optional[_Iterable[_Union[Mission, _Mapping]]] = ...) -> None: ...

class CancelMissionRequest(_message.Message):
    __slots__ = ("mission_id",)
    MISSION_ID_FIELD_NUMBER: _ClassVar[int]
    mission_id: str
    def __init__(self, mission_id: _Optional[str] = ...) -> None: ...

class CancelMissionResponse(_message.Message):
    __slots__ = ("mission",)
    MISSION_FIELD_NUMBER: _ClassVar[int]
    mission: Mission
    def __init__(self, mission: _Optional[_Union[Mission, _Mapping]] = ...) -> None: ...
