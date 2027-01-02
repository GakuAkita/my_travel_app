// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'itinerary_section.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

TableSection _$TableSectionFromJson(Map<String, dynamic> json) => TableSection(
  id: json['id'] as String,
  tableData: ItineraryTable.fromJson(json['tableData'] as Map<String, dynamic>),
);

Map<String, dynamic> _$TableSectionToJson(TableSection instance) =>
    <String, dynamic>{
      'id': instance.id,
      'tableData': instance.tableData.toJson(),
    };
