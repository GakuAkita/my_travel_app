import 'package:freezed_annotation/freezed_annotation.dart';
import 'package:my_travel_app/data/model/itinerary_table/itinerary_table.dart';
import 'package:uuid/uuid.dart';

part 'itinerary_section.freezed.dart';
part 'itinerary_section.g.dart';

@freezed
abstract class ItinerarySection with _$ItinerarySection {
  const factory ItinerarySection.markdown({
    required String id,
    required String title,
    required String content,
  }) = MarkdownSection;

  @JsonSerializable(explicitToJson: true)
  const factory ItinerarySection.table({required String id, required ItineraryTable tableData}) =
      TableSection;

  const factory ItinerarySection.space({required String id}) = SpaceSection;

  /// fromJsonは必ず「=>」で書く。{ }で書くとfreezedがJSON用のコードを生成してくれない。
  /// 旧データの変換は_migrateLegacyJsonに書く。
  factory ItinerarySection.fromJson(Map<String, dynamic> json) =>
      _$ItinerarySectionFromJson(_migrateLegacyJson(json));

  /* 旧データの後方互換性 */
  static Map<String, dynamic> _migrateLegacyJson(Map<String, dynamic> json) {
    Map<String, dynamic> newJson = Map<String, dynamic>.from(json);

    /* 旧キー "type" -> "runtimeType" */
    if (newJson.containsKey('type') && !newJson.containsKey('runtimeType')) {
      newJson['runtimeType'] = newJson['type'];
    }

    /* 旧値の変換 */
    /* default_tableをtableに変換 */
    /* 後方互換性 */
    switch (newJson['runtimeType']) {
      case "default_table":
        newJson['runtimeType'] = 'table';
        break;
      default:
        break;
    }

    /* idが空のときの対策。既存のデータはidがないものがある。後方互換性 */
    if (!newJson.containsKey('id')) {
      newJson['id'] = const Uuid().v4();
    }

    return newJson;
  }

  /* staticでemptyを渡せるようにする */
  static ItinerarySection emptyMarkdown() =>
      ItinerarySection.markdown(id: const Uuid().v4(), title: '', content: '');

  static ItinerarySection emptyTable() =>
      ItinerarySection.table(id: const Uuid().v4(), tableData: ItineraryTable());

  static ItinerarySection emptySpace() => ItinerarySection.space(id: const Uuid().v4());
}
