import 'package:widgetbook/widgetbook.dart';

import 'use_case.dart';
import 'use_cases/assignment_choice/assignment_choice.dart';
import 'use_cases/buttons/app_button.dart';
import 'use_cases/chat_composer/chat_composer.dart';
import 'use_cases/chat_emoji/chat_emoji_picker.dart';
import 'use_cases/chat_members/chat_members.dart';
import 'use_cases/chat_message/chat_message.dart';
import 'use_cases/chat_conversation_view/chat_conversation_view.dart';
import 'use_cases/chat_new_room/chat_new_room.dart';
import 'use_cases/chat_room_actions/chat_room_actions.dart';
import 'use_cases/chat_rooms/chat_rooms.dart';
import 'use_cases/chat_timeline/chat_timeline.dart';
import 'use_cases/chat_unsent/chat_unsent.dart';
import 'use_cases/chat_visit/chat_visit_card.dart';
import 'use_cases/care_slot_list/care_slot_list.dart';
import 'use_cases/date_time_fields/date_field.dart';
import 'use_cases/date_time_fields/time_field.dart';
import 'use_cases/day_review_table/soll_ist_table.dart';
import 'use_cases/day_timeline/day_timeline.dart';
import 'use_cases/editable_list/editable_list.dart';
import 'use_cases/filter_bar/filter_bar.dart';
import 'use_cases/kpi/kpi_card.dart';
import 'use_cases/kpi/kpi_grid.dart';
import 'use_cases/form_dialog/form_dialog.dart';
import 'use_cases/filter_bar/month_stepper.dart';
import 'use_cases/nahbar_table/nahbar_table.dart';
import 'use_cases/planning_board/planning_board.dart';
import 'use_cases/record_tabs/record_tabs.dart';
import 'use_cases/screens/visit_besonderheiten.dart';
import 'use_cases/signature_dialog/signature_dialog.dart';
import 'use_cases/search_select/search_select.dart';
import 'use_cases/series_rhythm_fields/series_rhythm_fields.dart';
import 'use_cases/utilization_chart/utilization_chart.dart';
import 'use_cases/widgets/appearance_switch.dart';
import 'use_cases/widgets/avatar.dart';
import 'use_cases/widgets/care_level_chip.dart';
import 'use_cases/widgets/cell.dart';
import 'use_cases/widgets/confirm_action.dart';
import 'use_cases/legend/legend.dart';
import 'use_cases/widgets/dashed_box.dart';
import 'use_cases/widgets/ellipsis_text.dart';
import 'use_cases/widgets/empty_state.dart';
import 'use_cases/widgets/entry_card.dart';
import 'use_cases/widgets/export_button.dart';
import 'use_cases/widgets/info_row.dart';
import 'use_cases/widgets/invoice_status_chip.dart';
import 'use_cases/widgets/load_error.dart';
import 'use_cases/widgets/mobile_card.dart';
import 'use_cases/widgets/page_header.dart';
import 'use_cases/widgets/pull_to_refresh.dart';
import 'use_cases/widgets/quick_pick_chips.dart';
import 'use_cases/widgets/responsive_table.dart';
import 'use_cases/widgets/run_api_action.dart';
import 'use_cases/widgets/section_card.dart';
import 'use_cases/widgets/show_notice.dart';
import 'use_cases/widgets/soft_progress.dart';
import 'use_cases/widgets/status_chip.dart';
import 'use_cases/widgets/suggestion_details.dart';
import 'use_cases/widgets/swipe_switcher.dart';
import 'use_cases/widgets/loading_state.dart';
import 'use_cases/widgets/warning_notice.dart';
import 'use_cases/year_planner/year_planner.dart';

/// The whole tree: one folder per home file of the inventory, one component
/// per inventory name, one use case per variant and state.
final List<WidgetbookNode> catalog = [
  home('record_tabs.dart', [recordTabs()]),
  home('widgets.dart', [
    pageHeader(),
    sectionCard(),
    statusChip(),
    careLevelChip(),
    invoiceStatusChip(),
    emptyState(),
    loadingState(),
    ellipsisText(),
    loadError(),
    warningNotice(),
    appearanceSwitch(),
    avatar(),
    cell(),
    confirmActionComponent(),
    dashedBox(),
    legend(),
    entryCard(),
    exportButton(),
    infoRow(),
    mobileCard(),
    pullToRefresh(),
    quickPickChips(),
    responsiveTable(),
    runApiActionComponent(),
    showNoticeComponent(),
    softProgress(),
    suggestionDetails(),
    swipeSwitcher(),
  ]),
  home('buttons.dart', [appButton(), appIconButton()]),
  home('kpi.dart', [kpiCard(), kpiGrid()]),
  home('nahbar_table.dart', [nahbarTable()]),
  home('search_select.dart', [searchSelect(), multiSearchSelect()]),
  home('date_time_fields.dart', [dateField(), timeField()]),
  home('series_rhythm_fields.dart', [seriesRhythmFields()]),
  home('filter_bar.dart', [
    monthStepper(),
    weekStepper(),
    dayStepper(),
    weekPairStepper(),
    viewSwitch(),
    utilizationViewSwitch(),
    filterPanel(),
    filterDropdown(),
    columnFilterButton(),
    filterSearchField(),
    filterSearchSelect(),
  ]),
  home('form_dialog.dart', [formDialog()]),
  home('assignment_choice.dart', [assignmentChoice()]),
  home('signature_dialog.dart', [showSignatureDialogComponent()]),
  home('care_slot_list.dart', [careSlotList()]),
  home('editable_list.dart', [editableList()]),
  home('day_timeline.dart', [dayTimeline()]),
  home('day_review_table.dart', [sollIstTable()]),
  home('utilization_chart.dart', [utilizationChart()]),
  home('year_planner.dart', [yearPlanner()]),
  home('chat_rooms.dart', [chatRoomList(), chatRoomEntry(), chatNewMark()]),
  home('chat_visit.dart', [chatVisitCard(), chatVisitPicker()]),
  home('chat_emoji.dart', [chatEmojiPicker()]),
  home('chat_message.dart', [chatMessage()]),
  home('chat_timeline.dart', [chatTimeline(), chatDivider(), chatRoomNote()]),
  home('chat_composer.dart', [chatComposer()]),
  home('chat_conversation_view.dart', [chatConversationView()]),
  home('chat_new_room.dart', [newRoomDialog(), showNewRoomDialogCase()]),
  home('chat_members.dart', [chatMemberList(), showChatMembersCase()]),
  home('chat_room_actions.dart', [chatRoomActions(), openNewRoomCase()]),
  home('chat_unsent.dart', [chatUnsentList(), chatNotSentMark()]),
  home('planning_board.dart', [
    planningBoard(),
    planningBoardList(),
    demandCard(),
    dropBar(),
    moveBar(),
    suggestionPanel(),
    suggestionBadge(),
    plusMinusCell(),
  ]),
  home('screens/visit_besonderheiten.dart', [visitBesonderheiten()]),
];

/// Every component of [nodes], however deep the folders nest them.
Iterable<WidgetbookComponent> componentsOf(List<WidgetbookNode> nodes) sync* {
  for (final node in nodes) {
    if (node is WidgetbookComponent) {
      yield node;
    } else {
      yield* componentsOf(node.children ?? const []);
    }
  }
}
