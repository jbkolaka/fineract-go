package config

// MapstructMapperConfig is the MapStruct mapper configuration.
//
// In Java this is a @MapperConfig with componentModel = SPRING, unmappedTargetPolicy
// = ERROR, builder disabled, uses ExternalIdMapper, and constructor injection.
// Go has no annotation processor or MapStruct; mappers are plain structs with
// explicit mapping functions (per the earlier mapper conversions), and these
// configuration options have no Go equivalents.
type MapstructMapperConfig struct{}
