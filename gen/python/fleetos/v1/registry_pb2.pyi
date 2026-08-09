from fleetos.v1 import common_pb2 as _common_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from typing import ClassVar as _ClassVar, Iterable as _Iterable, Mapping as _Mapping, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class RobotAvailability(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    ROBOT_AVAILABILITY_UNSPECIFIED: _ClassVar[RobotAvailability]
    ROBOT_AVAILABILITY_ONLINE: _ClassVar[RobotAvailability]
    ROBOT_AVAILABILITY_OFFLINE: _ClassVar[RobotAvailability]
ROBOT_AVAILABILITY_UNSPECIFIED: RobotAvailability
ROBOT_AVAILABILITY_ONLINE: RobotAvailability
ROBOT_AVAILABILITY_OFFLINE: RobotAvailability

class RobotCapability(_message.Message):
    __slots__ = ("name", "version")
    NAME_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    name: str
    version: str
    def __init__(self, name: _Optional[str] = ..., version: _Optional[str] = ...) -> None: ...

class RobotRecord(_message.Message):
    __slots__ = ("robot_id", "display_name", "capabilities", "availability", "operating_state", "pose", "battery_percent", "registered_at", "last_heartbeat_at")
    ROBOT_ID_FIELD_NUMBER: _ClassVar[int]
    DISPLAY_NAME_FIELD_NUMBER: _ClassVar[int]
    CAPABILITIES_FIELD_NUMBER: _ClassVar[int]
    AVAILABILITY_FIELD_NUMBER: _ClassVar[int]
    OPERATING_STATE_FIELD_NUMBER: _ClassVar[int]
    POSE_FIELD_NUMBER: _ClassVar[int]
    BATTERY_PERCENT_FIELD_NUMBER: _ClassVar[int]
    REGISTERED_AT_FIELD_NUMBER: _ClassVar[int]
    LAST_HEARTBEAT_AT_FIELD_NUMBER: _ClassVar[int]
    robot_id: str
    display_name: str
    capabilities: _containers.RepeatedCompositeFieldContainer[RobotCapability]
    availability: RobotAvailability
    operating_state: _common_pb2.RobotOperatingState
    pose: _common_pb2.Pose2D
    battery_percent: float
    registered_at: _timestamp_pb2.Timestamp
    last_heartbeat_at: _timestamp_pb2.Timestamp
    def __init__(self, robot_id: _Optional[str] = ..., display_name: _Optional[str] = ..., capabilities: _Optional[_Iterable[_Union[RobotCapability, _Mapping]]] = ..., availability: _Optional[_Union[RobotAvailability, str]] = ..., operating_state: _Optional[_Union[_common_pb2.RobotOperatingState, str]] = ..., pose: _Optional[_Union[_common_pb2.Pose2D, _Mapping]] = ..., battery_percent: _Optional[float] = ..., registered_at: _Optional[_Union[_timestamp_pb2.Timestamp, _Mapping]] = ..., last_heartbeat_at: _Optional[_Union[_timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class RegisterRobotRequest(_message.Message):
    __slots__ = ("robot_id", "display_name", "capabilities")
    ROBOT_ID_FIELD_NUMBER: _ClassVar[int]
    DISPLAY_NAME_FIELD_NUMBER: _ClassVar[int]
    CAPABILITIES_FIELD_NUMBER: _ClassVar[int]
    robot_id: str
    display_name: str
    capabilities: _containers.RepeatedCompositeFieldContainer[RobotCapability]
    def __init__(self, robot_id: _Optional[str] = ..., display_name: _Optional[str] = ..., capabilities: _Optional[_Iterable[_Union[RobotCapability, _Mapping]]] = ...) -> None: ...

class RegisterRobotResponse(_message.Message):
    __slots__ = ("robot",)
    ROBOT_FIELD_NUMBER: _ClassVar[int]
    robot: RobotRecord
    def __init__(self, robot: _Optional[_Union[RobotRecord, _Mapping]] = ...) -> None: ...

class HeartbeatRobotRequest(_message.Message):
    __slots__ = ("robot_id", "observed_at", "operating_state", "pose", "battery_percent")
    ROBOT_ID_FIELD_NUMBER: _ClassVar[int]
    OBSERVED_AT_FIELD_NUMBER: _ClassVar[int]
    OPERATING_STATE_FIELD_NUMBER: _ClassVar[int]
    POSE_FIELD_NUMBER: _ClassVar[int]
    BATTERY_PERCENT_FIELD_NUMBER: _ClassVar[int]
    robot_id: str
    observed_at: _timestamp_pb2.Timestamp
    operating_state: _common_pb2.RobotOperatingState
    pose: _common_pb2.Pose2D
    battery_percent: float
    def __init__(self, robot_id: _Optional[str] = ..., observed_at: _Optional[_Union[_timestamp_pb2.Timestamp, _Mapping]] = ..., operating_state: _Optional[_Union[_common_pb2.RobotOperatingState, str]] = ..., pose: _Optional[_Union[_common_pb2.Pose2D, _Mapping]] = ..., battery_percent: _Optional[float] = ...) -> None: ...

class HeartbeatRobotResponse(_message.Message):
    __slots__ = ("robot",)
    ROBOT_FIELD_NUMBER: _ClassVar[int]
    robot: RobotRecord
    def __init__(self, robot: _Optional[_Union[RobotRecord, _Mapping]] = ...) -> None: ...

class GetRobotRequest(_message.Message):
    __slots__ = ("robot_id",)
    ROBOT_ID_FIELD_NUMBER: _ClassVar[int]
    robot_id: str
    def __init__(self, robot_id: _Optional[str] = ...) -> None: ...

class GetRobotResponse(_message.Message):
    __slots__ = ("robot",)
    ROBOT_FIELD_NUMBER: _ClassVar[int]
    robot: RobotRecord
    def __init__(self, robot: _Optional[_Union[RobotRecord, _Mapping]] = ...) -> None: ...

class ListRobotsRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class ListRobotsResponse(_message.Message):
    __slots__ = ("robots",)
    ROBOTS_FIELD_NUMBER: _ClassVar[int]
    robots: _containers.RepeatedCompositeFieldContainer[RobotRecord]
    def __init__(self, robots: _Optional[_Iterable[_Union[RobotRecord, _Mapping]]] = ...) -> None: ...
