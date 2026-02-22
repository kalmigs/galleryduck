(function () {
  function stopOngoingAnimation(content) {
    if (content._collapseTimer) {
      window.clearTimeout(content._collapseTimer);
      content._collapseTimer = null;
    }
    if (content._collapseOnEnd) {
      content.removeEventListener("transitionend", content._collapseOnEnd);
      content._collapseOnEnd = null;
    }
  }

  function initCollapsibles(root) {
    var scope = root || document;
    var sections = scope.querySelectorAll("[data-collapsible]");
    sections.forEach(function (section) {
      var trigger = section.querySelector("[data-collapsible-trigger]");
      var content = section.querySelector("[data-collapsible-content]");
      var icon = section.querySelector("[data-collapsible-icon]");
      var iconDown = section.querySelector("[data-collapsible-icon-down]");
      var iconUp = section.querySelector("[data-collapsible-icon-up]");
      if (!trigger || !content) return;

      content.style.overflow = "hidden";
      content.style.transition = "max-height 180ms ease, opacity 180ms ease";

      function setOpen(open, animate) {
        var shouldAnimate = animate === true;
        stopOngoingAnimation(content);
        section.dataset.collapsibleOpen = open ? "true" : "false";
        trigger.setAttribute("aria-expanded", open ? "true" : "false");

        if (open) {
          content.classList.remove("hidden");
          if (!shouldAnimate) {
            content.style.opacity = "1";
            content.style.maxHeight = "none";
          } else {
            content.style.opacity = "0";
            content.style.maxHeight = "0px";
            // Force layout so transition starts from collapsed state.
            content.offsetHeight;
            requestAnimationFrame(function () {
              content.style.opacity = "1";
              content.style.maxHeight = content.scrollHeight + "px";
            });
            content._collapseOnEnd = function (event) {
              if (event.propertyName !== "max-height") return;
              if (section.dataset.collapsibleOpen === "true") {
                content.style.maxHeight = "none";
              }
              stopOngoingAnimation(content);
            };
            content.addEventListener("transitionend", content._collapseOnEnd);
            // Fallback for interrupted transitions.
            content._collapseTimer = window.setTimeout(function () {
              if (section.dataset.collapsibleOpen === "true") {
                content.style.maxHeight = "none";
              }
              stopOngoingAnimation(content);
            }, 260);
          }
        } else {
          if (!shouldAnimate) {
            content.style.opacity = "0";
            content.style.maxHeight = "0px";
            content.classList.add("hidden");
          } else {
            if (content.style.maxHeight === "none") {
              content.style.maxHeight = content.scrollHeight + "px";
            } else {
              content.style.maxHeight = content.scrollHeight + "px";
            }
            // Force layout so close transition starts from expanded state.
            content.offsetHeight;
            content.style.maxHeight = content.scrollHeight + "px";
            content.style.opacity = "1";
            requestAnimationFrame(function () {
              content.style.maxHeight = "0px";
              content.style.opacity = "0";
            });
            content._collapseOnEnd = function (event) {
              if (event.propertyName !== "max-height") return;
              if (section.dataset.collapsibleOpen !== "true") {
                content.classList.add("hidden");
              }
              stopOngoingAnimation(content);
            };
            content.addEventListener("transitionend", content._collapseOnEnd);
            // Fallback for interrupted transitions.
            content._collapseTimer = window.setTimeout(function () {
              if (section.dataset.collapsibleOpen !== "true") {
                content.classList.add("hidden");
              }
              stopOngoingAnimation(content);
            }, 260);
          }
        }

        if (iconDown && iconUp) {
          iconDown.classList.toggle("hidden", !open);
          iconUp.classList.toggle("hidden", open);
        }
        if (icon) {
          icon.style.transform = open ? "rotate(0deg)" : "rotate(-90deg)";
        }
      }

      var initialOpen = section.dataset.collapsibleOpen !== "false";
      setOpen(initialOpen, false);

      // Guard against duplicate bindings if init is called multiple times.
      if (!trigger.dataset.collapsibleBound) {
        trigger.addEventListener("click", function () {
          var open = section.dataset.collapsibleOpen !== "true";
          setOpen(open, true);
        });
        trigger.dataset.collapsibleBound = "1";
      }
    });
  }

  function initSubtypeFilters(root) {
    var scope = root || document;
    var containers = scope.querySelectorAll("[data-subtype-filter]");
    containers.forEach(function (container) {
      var master = container.querySelector("input[name='__subtypes_all__']");
      var items = container.querySelectorAll("input[name='sub_type']");
      if (!master || !items.length) {
        if (master) {
          master.checked = false;
          master.indeterminate = false;
          master.disabled = true;
        }
        return;
      }

      function syncMasterFromItems() {
        var checkedCount = 0;
        items.forEach(function (item) {
          if (item.checked) checkedCount += 1;
        });
        master.disabled = false;
        master.checked = checkedCount === items.length;
        master.indeterminate = checkedCount > 0 && checkedCount < items.length;
      }

      function setAllItems(checked) {
        items.forEach(function (item) {
          item.checked = checked;
        });
        syncMasterFromItems();
      }

      syncMasterFromItems();

      if (!master.dataset.subtypesBound) {
        master.addEventListener("change", function () {
          setAllItems(master.checked);
        });
        master.dataset.subtypesBound = "1";
      }

      items.forEach(function (item) {
        if (item.dataset.subtypeBound) return;
        item.addEventListener("change", function () {
          syncMasterFromItems();
        });
        item.dataset.subtypeBound = "1";
      });
    });
  }

  window.GalleryDuckUI = window.GalleryDuckUI || {};
  window.GalleryDuckUI.initCollapsibles = initCollapsibles;
  window.GalleryDuckUI.initSubtypeFilters = initSubtypeFilters;
})();
