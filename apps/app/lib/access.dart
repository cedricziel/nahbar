/// Which role may open which page. Follows the role checks of the API
/// (apps/api/internal/api/server.go and the handlers): a page is listed for a
/// role only when the API serves that role the data the page loads.
library;

const _desk = {'office', 'pdl', 'teamlead'};
const _billing = {'office', 'pdl'};

/// Roles per path prefix; a detail page such as `/clients/:id` shares the
/// roles of its list, and the longest prefix wins, so `/settings/webhooks/:id`
/// is stricter than `/settings`. Paths missing here, like `/login`, are open
/// to all.
const routeRoles = <String, Set<String>>{
  '/dashboard': _desk,
  '/termine': _desk,
  '/clients': _desk,
  '/budgets': _desk,
  '/employees': _desk,
  '/schedule': _desk,
  '/utilization': _desk,
  '/vacation': _desk,
  '/invoices': _billing,
  '/dunning': _billing,
  '/travel': _desk,
  '/settings': _desk,
  '/settings/changes': _billing,
  '/settings/webhooks': {'office'},
  '/assistant': _desk,
  '/field': {..._desk, 'field'},
  '/visits': {..._desk, 'field'},
  '/betreuung': {'client'},
};

String homeFor(String role) => switch (role) {
  'field' => '/field',
  'client' => '/betreuung',
  _ => '/dashboard',
};

bool mayOpen(String role, String path) {
  final segments = Uri.parse(path).pathSegments;
  for (var length = segments.length; length > 0; length--) {
    final roles = routeRoles['/${segments.take(length).join('/')}'];
    if (roles != null) return roles.contains(role);
  }
  return true;
}

/// The role's home when [path] is closed to [role]; null lets it through.
String? redirectFor(String role, String path) =>
    mayOpen(role, path) ? null : homeFor(role);
