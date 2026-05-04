(function() {
    function bindAfterSwapListener() {
        if (!document.body || document.body.dataset.sortableSwapListenerBound === "true") {
            return;
        }

        document.body.addEventListener("htmx:afterSwap", initSortableTaskList);
        document.body.dataset.sortableSwapListenerBound = "true";
    }

    function initSortableTaskList() {
        const list = document.getElementById("task-list");
        if (!list) {
            return;
        }

        if (list.dataset.sortableInitialized === "true") {
            return;
        }

        if (typeof window.Sortable === "undefined") {
            return;
        }

        window.Sortable.create(list, {
            animation: 150,
            handle: ".task-drag-handle",
            forceFallback: true,
            fallbackClass: "sortable-fallback-invisible",
            onEnd: function() {
                if (typeof window.htmx !== "undefined") {
                    window.htmx.trigger(document.body, "tasks:reordered");
                }
            },
        });

        list.dataset.sortableInitialized = "true";
    }

    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", function() {
            bindAfterSwapListener();
            initSortableTaskList();
        });
    } else {
        bindAfterSwapListener();
        initSortableTaskList();
    }
})();
