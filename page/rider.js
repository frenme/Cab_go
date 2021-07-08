(function () {
  var e = React.createElement;
  var Cab = window.Cab;

  function options(areas) {
    return (areas || []).map(function (area) {
      return e("option", { key: area, value: area }, area);
    });
  }

  Cab.Rider = function (props) {
    var profileState = React.useState(Cab.readProfile("taxi.rider"));
    var profile = profileState[0];
    var setProfile = profileState[1];
    var nameState = React.useState("");
    var name = nameState[0];
    var setName = nameState[1];
    var fromState = React.useState("");
    var from = fromState[0];
    var setFrom = fromState[1];
    var toState = React.useState("");
    var to = toState[0];
    var setTo = toState[1];
    var noteState = React.useState("");
    var note = noteState[0];
    var setNote = noteState[1];
    var fareState = React.useState(null);
    var fare = fareState[0];
    var setFare = fareState[1];
    var fareErrState = React.useState("");
    var fareErr = fareErrState[0];
    var setFareErr = fareErrState[1];
    var tripsState = React.useState([]);
    var trips = tripsState[0];
    var setTrips = tripsState[1];
    var errState = React.useState("");
    var err = errState[0];
    var setErr = errState[1];

    React.useEffect(function () {
      if (!props.areas || !props.areas.length) {
        return;
      }
      if (!from) {
        setFrom(props.areas.indexOf("Center") >= 0 ? "Center" : props.areas[0]);
      }
      if (!to) {
        setTo(props.areas.indexOf("Airport") >= 0 ? "Airport" : props.areas[props.areas.length - 1]);
      }
    }, [props.areas]);

    React.useEffect(function () {
      if (!from || !to) {
        return undefined;
      }
      var stop = false;
      Cab.api("/api/fare?from=" + encodeURIComponent(from) + "&to=" + encodeURIComponent(to)).then(function (res) {
        if (stop) {
          return;
        }
        if (!res.ok) {
          setFare(null);
          setFareErr(res.data.error || "bad area");
          return;
        }
        setFare(res.data.fare);
        setFareErr("");
      });
      return function () {
        stop = true;
      };
    }, [from, to]);

    function refresh() {
      if (!profile) {
        return;
      }
      Cab.api("/api/trips?rider=" + encodeURIComponent(profile.id)).then(function (res) {
        if (res.ok) {
          setTrips(res.data.trips || []);
        }
      });
    }

    React.useEffect(function () {
      if (!profile) {
        return undefined;
      }
      var stop = false;
      function load() {
        if (!stop) {
          refresh();
        }
      }
      load();
      var timer = setInterval(load, 2000);
      return function () {
        stop = true;
        clearInterval(timer);
      };
    }, [profile ? profile.id : ""]);

    function saveRider(event) {
      event.preventDefault();
      Cab.post("/api/riders", { name: name }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad name");
          return;
        }
        Cab.writeProfile("taxi.rider", res.data);
        setProfile(res.data);
        setErr("");
      });
    }

    function ask(event) {
      event.preventDefault();
      Cab.post("/api/trips", {
        riderId: profile.id,
        from: from,
        to: to,
        note: note
      }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad trip");
          return;
        }
        setErr("");
        setNote("");
        refresh();
      });
    }

    function cancel(trip) {
      Cab.post("/api/trips/cancel", { tripId: trip.id, riderId: profile.id }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "not open");
          return;
        }
        setErr("");
        refresh();
      });
    }

    function forget() {
      localStorage.removeItem("taxi.rider");
      setProfile(null);
      setTrips([]);
      setName("");
    }

    var form = e("form", { className: "ticket", onSubmit: saveRider },
      e("p", { className: "kicker" }, "Rider"),
      e("h2", null, "What is your name?"),
      e(Cab.Field, { label: "Name" },
        e("input", { value: name, onChange: function (event) { setName(event.target.value); } })
      ),
      e(Cab.Banner, { text: err }),
      e("button", { className: "btn block", type: "submit" }, "Continue")
    );
    if (profile) {
      form = e("form", { className: "ticket", onSubmit: ask },
        e("div", { className: "slip-top" },
          e("p", { className: "kicker" }, "Rider"),
          e("button", { type: "button", className: "text-btn", onClick: forget }, "Not me")
        ),
        e("h2", null, profile.name),
        e(Cab.Field, { label: "Pickup" },
          e("select", { value: from, onChange: function (event) { setFrom(event.target.value); } }, options(props.areas))
        ),
        e(Cab.Field, { label: "Dropoff" },
          e("select", { value: to, onChange: function (event) { setTo(event.target.value); } }, options(props.areas))
        ),
        e(Cab.Field, { label: "Note" },
          e("input", {
            value: note,
            placeholder: "Two bags",
            onChange: function (event) { setNote(event.target.value); }
          })
        ),
        e("div", { className: "fare-line" },
          e("em", null, fareErr || "Fare"),
          e("strong", null, fare === null ? "—" : Cab.money(fare))
        ),
        e(Cab.Banner, { text: err }),
        e("button", { className: "btn block", type: "submit", disabled: fare === null }, "Ask for a taxi")
      );
    }

    return e("div", { className: "desk" },
      form,
      e("section", null,
        e("h2", { className: "list-title" }, "Your trips"),
        trips.length ? e("div", { className: "list" }, trips.map(function (trip) {
          var action = null;
          if (trip.status === "open") {
            action = e("div", { className: "row" },
              e("button", {
                type: "button",
                className: "btn ghost small",
                onClick: function () { cancel(trip); }
              }, "Cancel")
            );
          }
          return e(Cab.Slip, { key: trip.id, trip: trip, action: action });
        })) : e("div", { className: "empty" },
          e("strong", null, "No trips yet"),
          e("p", null, "The fare is shown on the ticket before you ask.")
        )
      )
    );
  };
})();
